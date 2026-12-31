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

// flight is the way of a thrown bomb. The place of the bomb is where it started, or bounced the last time.
type flight struct {
	dir   direction
	to    int // The tile where it comes down.
	left  int // Ticks.
	total int
}

// canRoll reports whether a sliding bomb can go on a tile.
func (w *world) canRoll(cell int) bool {
	if !w.isPlain(cell) || w.cellOf(w.player.place) == cell && !w.isDying() {
		return false
	}
	for i := range w.enemies {
		if e := &w.enemies[i]; e.isLiving() && w.cellOf(e.place) == cell {
			return false
		}
	}
	return true
}

// canKick reports whether the player can push the bomb on the next tile, or it already moves away.
func (w *world) canKick(next int, d direction) bool {
	b := w.bombAt(next)
	if !w.extras.isOn || !w.powers.Kick || b == nil || b.state != bombLies {
		return false
	}
	return b.slide == d && !b.isSlow || b.isLoose(d) && w.canRoll(w.next(next, d))
}

// isLoose reports whether a bomb can be kicked in a direction. A belt that moves it doesn't matter.
func (b *bomb) isLoose(d direction) bool {
	return (b.slide == dirNone || b.isSlow) && (b.isCenter() || d.isHorizontal())
}

// heatBomb lets a bomb that gets into a flame explode.
func (w *world) heatBomb(cell int) {
	if w.flames[cell] > 0 {
		w.hitTile(cell, dirNone, w.flameChain[cell])
	}
}

// tryKick lets the bomb on the next tile slide if the player runs against it.
func (w *world) tryKick(d direction) {
	if !w.extras.isOn || w.player.before(d) {
		return
	}
	next := w.next(w.cellOf(w.player.place), d)
	if b := w.bombAt(next); b != nil && b.isLoose(d) && w.canKick(next, d) {
		b.slide, b.isSlow, b.isBack = d, false, false
		w.emit(event{kind: evKick, cell: next, dir: d})
	}
}

// slideBomb moves a bomb that was kicked or that lies on a belt.
func (w *world) slideBomb(b *bomb, i int) {
	if !w.extras.isOn {
		return
	}
	cell := w.cellOf(b.place)
	if b.slide == dirNone {
		if d := w.beltDir(cell); d == dirNone || !w.canRoll(w.next(cell, d)) {
			return
		}
		b.slide, b.isSlow, b.isBack = w.beltDir(cell), true, false
	}
	units := kickSpeed
	switch {
	case b.isSlow && w.n%beltBombTicks != 0:
		return
	case b.isSlow:
		units = 1
	case w.extras.ground[cell] == groundIce:
		units = iceKickSpeed
	}
	for range units {
		cell = w.cellOf(b.place)
		if b.isCenter() && !w.rollsOn(b, i, &cell) {
			b.slide = dirNone
			if !b.isSlow {
				w.emit(event{kind: evBombStops, cell: cell})
			}
			return
		}
		w.bombGrid[cell] = 0
		b.go1(b.slide)
		if next := w.cellOf(b.place); next != cell {
			b.hasPorted = false
			if !w.canRoll(next) { // Something got there first, so the bomb goes back.
				b.go1(b.slide.opposite())
				b.slide, b.isBack = b.slide.opposite(), true
			}
		}
		w.bombGrid[w.cellOf(b.place)] = uint8(i + 1)
		if now := w.cellOf(b.place); now != cell {
			if w.heatBomb(now); b.state != bombLies {
				return
			}
		}
	}
}

// rollsOn reports whether a bomb at the center of a tile goes on. It can go through a portal first.
func (w *world) rollsOn(b *bomb, i int, cell *int) bool {
	if b.isBack {
		return false
	}
	if out := w.portalExit(*cell); out != *cell && !b.isSlow && !b.hasPorted && w.canRoll(out) {
		w.emit(event{kind: evPortal, cell: *cell, n: out})
		w.bombGrid[*cell], w.bombGrid[out] = 0, uint8(i+1)
		x, y := w.xy(out)
		b.place, b.hasPorted, *cell = placeAt(x, y), true, out
	}
	if b.isSlow {
		if b.slide = w.beltDir(*cell); b.slide == dirNone {
			return false
		}
	}
	return w.canRoll(w.next(*cell, b.slide))
}

// throwBomb throws the bomb on the tile of the player, or on the next one.
func (w *world) throwBomb() {
	if !w.extras.isOn || !w.powers.Throw {
		return
	}
	cell, d := w.cellOf(w.player.place), w.player.dir
	b := w.bombAt(cell)
	if b == nil {
		b = w.bombAt(w.next(cell, d))
	}
	if b == nil || b.state != bombLies {
		return
	}
	from := w.cellOf(b.place)
	to, ok := w.landing(from, d)
	if !ok {
		w.emit(event{kind: evNoThrow, cell: from, dir: d})
		return
	}
	w.bombGrid[from] = 0
	b.state, b.slide = bombFlies, dirNone
	b.place = placeAt(b.x, b.y)
	b.flight = flight{dir: d, to: to, left: throwTicks, total: throwTicks}
	w.emit(event{kind: evThrow, cell: from, dir: d})
}

// landing returns where a bomb comes down that is thrown from a tile, and whether there is a free tile from
// there on.
func (w *world) landing(from int, d direction) (int, bool) {
	to := from
	for range throwDist {
		if to = w.next(to, d); w.isBorder(to) {
			return 0, false
		}
	}
	for cell := to; !w.isBorder(cell); cell = w.next(cell, d) {
		if w.isPlain(cell) {
			return to, true
		}
	}
	return 0, false
}

func (w *world) isBorder(cell int) bool {
	x, y := w.xy(cell)
	return x == 0 || y == 0 || x == w.w-1 || y == w.h-1
}

// flyBomb moves a thrown bomb, and lets it land or bounce.
func (w *world) flyBomb(b *bomb, i int) {
	f := &b.flight
	if f.left--; f.left > 0 {
		return
	}
	x, y := w.xy(f.to)
	b.place = placeAt(x, y)
	if !w.isPlain(f.to) {
		if w.isBorder(w.next(f.to, f.dir)) { // The free tile was taken during the flight.
			f.dir = f.dir.opposite()
		}
		w.emit(event{kind: evLand, cell: f.to})
		f.to = w.next(f.to, f.dir)
		f.left, f.total = bounceTicks, bounceTicks
		return
	}
	b.state = bombLies
	w.bombGrid[f.to] = uint8(i + 1)
	w.emit(event{kind: evLand, cell: f.to, n: 1})
	w.heatBomb(f.to)
	for j := range w.enemies {
		if e := &w.enemies[j]; e.isLiving() && w.cellOf(e.place) == f.to {
			e.stun = stunTicks
			w.emit(event{kind: evStun, cell: f.to, typ: e.typ})
		}
	}
}
