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

import "strconv"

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

// Flues, warps and vines. enterArea in world.go switches between the areas.

// trip is the way through a flue. world.wait counts its ticks: the first half
// goes in, the second half comes out. A view cuts the player off at the
// entrance in col and row, and does not draw them while hidden.
type trip struct {
	col, row int // Rim or mouth that the player is at.
	lying    bool
	hidden   bool // Arrival without a flue: the player is not there yet.
	area     int  // Target.
	arrive   int  // Column in the target.
	warp     int  // World of a warp, or 0.
}

// vine is the vine that grows. tip is its upper end in subs, for the view.
type vine struct {
	area, col, tip int
	growing        bool
}

// entrances returns the flues of an area that can be entered, for their smoke.
// at is the left rim or the mouth.
func (d *areaDef) entrances() []linkDef {
	var all []linkDef
	for _, l := range d.links {
		if l.kind == linkFlue || l.kind == linkWarp {
			all = append(all, l)
		}
	}
	return all
}

// nextLevel returns the level that comes after a won one: the first of the
// world of a warp, else the next one of the file.
func (w *world) nextLevel() string {
	if w.warp != 0 {
		return strconv.Itoa(w.warp) + "-1"
	}
	return w.lv.next
}

// atEntrance reports whether the keys and the place of the player enter a flue.
func (w *world) atEntrance(in action, l *linkDef) bool {
	p := &w.p
	x, y := l.at.col*tileSize, l.at.row*tileSize
	if l.lying {
		return in.dir == 1 && p.x+p.w == x && (p.onGround || w.swimming()) && p.y > y && p.y <= y+2*tileSize
	}
	return in.duck && p.onGround && p.y == y && p.x >= x && p.x+p.w <= x+2*tileSize
}

// updateFlue is called at the start of the movement of the player. If the
// player enters a flue, it sets statusFlue and returns true.
func (w *world) updateFlue(in action) bool {
	if w.status != statusPlay {
		return false
	}
	links := w.here().def.links
	for i := range links {
		l := &links[i]
		if l.kind != linkFlue && l.kind != linkWarp || !w.atEntrance(in, l) {
			continue
		}
		p := &w.p
		w.trip = trip{col: l.at.col, row: l.at.row, lying: l.lying, area: l.area, arrive: l.arrive, warp: l.world}
		w.status, w.wait = statusFlue, 0
		p.vx, p.vy, p.lift, p.spring, p.onGround, p.skidding = 0, 0, 0, 0, false, false
		w.emit(evFlue, p.midX(), p.y, 0, 0)
		w.emit(evPuff, p.midX(), p.y, 0, 0)
		return true
	}
	return false
}

// updateFlueTravel is a tick of statusFlue. The rest of the world and the timer
// stand still. The area that is left keeps its state, without its shots.
func (w *world) updateFlueTravel(in action) {
	p, t := &w.p, &w.trip
	// Keys that are held through the flue are not new presses.
	p.prevJump, p.prevRun = in.jump, in.run
	const half = flueTicks / 2
	w.wait++
	if w.wait == half && t.warp == 0 {
		w.leaveFlue()
	}
	// k is how deep the player is in the flue, from 0 to half.
	k := w.wait
	if w.wait >= half && t.warp == 0 {
		k = flueTicks - w.wait
	}
	k = min(k, half)
	switch {
	case t.hidden:
	case t.lying:
		p.x = t.col*tileSize - p.w + p.w*k/half
	default:
		p.y = t.row*tileSize + p.h*k/half
	}
	if w.wait < flueTicks {
		return
	}
	if t.warp != 0 {
		w.warp, w.status = t.warp, statusWon
		w.emit(evWarp, p.midX(), p.y, t.warp, 0)
		return
	}
	w.status, p.onGround = statusPlay, !t.hidden
	t.hidden = false
}

// leaveFlue goes to the target of a trip: out of the lying flue or the upright
// one in the arrival column, or else in from the top.
func (w *world) leaveFlue() {
	p, t := &w.p, &w.trip
	def := w.areas[t.area].def
	col, row, lying, found := t.arrive, 0, false, false
	for row = range rows {
		switch def.tiles[row*def.width+col] {
		case tileLyingMouthTop:
			lying, found = true, true
		case tileRimLeft:
			found = true
		}
		if found {
			break
		}
	}
	p.ducking, p.h = false, w.standHeight()
	t.col, t.row, t.lying, t.hidden = col, row, lying, !found
	switch {
	case !found:
		w.dropIn(t.area, col)
	case lying:
		w.enterArea(t.area, col, row+1)
		p.x = col*tileSize - p.w
		w.lookAtPlayer()
		p.x = col * tileSize // Still inside.
	default:
		w.enterArea(t.area, col, row-1)
		p.x = (col+1)*tileSize - p.w/2
		w.lookAtPlayer()
	}
	w.emit(evFlue, p.midX(), p.y, 1, 0)
	w.emit(evPuff, p.midX(), p.y, 0, 0)
}

// lookAtPlayer sets the scroll for an arrival. It may go back.
func (w *world) lookAtPlayer() {
	w.scroll = 0
	w.setScroll(w.p.x - arrivalLead)
	w.wake()
}

// dropIn puts the player into an area at the top of a column, falling.
func (w *world) dropIn(area, col int) {
	w.enterArea(area, col, 0)
	p := &w.p
	p.y, p.jump, p.airMax, p.late = p.h, 0, walkSpeed, 0
}

// vineCell returns the cell of a vine at the middle of the player.
func (w *world) vineCell() (col, row int, ok bool) {
	p, a := &w.p, w.here()
	col = p.midX() >> 16
	for row = (p.y - p.h) >> 16; row <= (p.y-1)>>16; row++ {
		if a.tileAt(col, row) == tileVine {
			return col, row, true
		}
	}
	return col, 0, false
}

// updateVine is called like updateFlue. It returns true while the player climbs
// (statusVine), and then moves them. Up takes hold of a vine, Left and Right
// let go to that side and jump jumps off.
func (w *world) updateVine(in action) bool {
	p, a := &w.p, w.here()
	if w.status == statusPlay {
		col, _, ok := w.vineCell()
		x := col*tileSize + tileSize/2 - p.w/2
		if !ok || !in.climb || a.solidIn(x, p.y, p.w, p.h) {
			return false
		}
		w.status = statusVine
		p.x, p.vx, p.vy, p.lift, p.spring = x, 0, 0, 0, 0
		p.onGround, p.skidding, p.series, p.early = false, false, 0, 0
		return true
	}
	if w.status != statusVine {
		return false
	}
	switch {
	case p.early > 0: // A new press of jump.
		w.status = statusPlay
		w.startJump()
		return false
	case in.dir != 0:
		p.dir = in.dir
		if nx := p.x + in.dir*(tileSize/2+unit); !a.solidIn(nx, p.y, p.w, p.h) && nx >= w.scroll {
			p.x = nx
			w.letGo()
		}
	case in.climb:
		if !a.solidIn(p.x, p.y-climbSpeed, p.w, p.h) {
			p.y -= climbSpeed
			// Not above the tip of a vine that still grows.
			if _, _, ok := w.vineCell(); !ok && p.y-p.h > 0 {
				p.y += climbSpeed
			}
		}
		if p.y-p.h <= 0 {
			w.climbOut()
		}
	case in.duck:
		ny := p.y + climbSpeed
		if a.solidIn(p.x, ny, p.w, p.h) {
			p.y, p.onGround = ny>>16<<16, true
			w.status = statusPlay
			return true
		}
		p.y = ny
		if _, _, ok := w.vineCell(); !ok {
			w.letGo()
		}
	}
	return true
}

// letGo ends the climbing, and the player falls.
func (w *world) letGo() {
	w.status = statusPlay
	w.takeOff()
	w.p.vy, w.p.late = 0, 0
}

// climbOut goes up into the room of the vine: onto the lowest ground of the
// arrival column, or in from the top if there is none.
func (w *world) climbOut() {
	p := &w.p
	col := p.midX() >> 16
	for _, l := range w.here().def.links {
		if l.kind != linkVine || l.at.col != col {
			continue
		}
		w.status = statusPlay
		a := &w.areas[l.area]
		for row := rows - 1; row > 0; row-- {
			if a.tileAt(l.arrive, row).solid() && !a.tileAt(l.arrive, row-1).solid() {
				w.enterArea(l.area, l.arrive, row-1)
				p.onGround = true
				return
			}
		}
		w.dropIn(l.area, l.arrive)
		return
	}
}

// growVine grows a vine out of the brick at a cell.
func (w *world) growVine(col, row int) {
	// A vine that still grows is finished at once.
	for w.vine.growing {
		w.updateVineGrowth()
	}
	w.vine = vine{area: w.cur, col: col, tip: row * tileSize, growing: true}
	w.emit(evVine, col*tileSize, row*tileSize, 0, 0)
}

// updateVineGrowth moves the tip of the vine up, to the top of the area or to
// the next solid tile.
func (w *world) updateVineGrowth() {
	v := &w.vine
	if !v.growing {
		return
	}
	a := &w.areas[v.area]
	next := max(v.tip-vineGrowSpeed, 0)
	row := next >> 16
	switch t := a.tileAt(v.col, row); {
	case t.solid() && next < v.tip && row < v.tip>>16:
		v.growing = false
		return
	case t == tileAir:
		a.setTile(v.col, row, tileVine)
	case t == tileChime: // The vine collects it.
		a.setTile(v.col, row, tileVine)
		w.addChime(v.col*tileSize+tileSize/2, row*tileSize)
	}
	v.tip = next
	v.growing = next > 0
}

// fellOut is called when the player is below the area. A room with a back line
// takes them there and returns true.
func (w *world) fellOut() bool {
	for _, l := range w.here().def.links {
		if l.kind == linkBack {
			w.dropIn(l.area, l.arrive)
			return true
		}
	}
	return false
}
