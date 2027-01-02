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

import "slices"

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

// action is the state of the keys in a tick. The world finds new presses itself.
type action struct {
	dir                    int // -1, 0 or 1.
	jump, run, duck, climb bool
}

// status is what the world is doing.
type status uint8

const (
	statusPlay  status = iota
	statusDying        // A life is lost, the player falls out of the picture.
	statusDead         // The life is over. The world does not change anymore.
	statusRope         // On the bell rope.
	statusCount        // Time into points and extra bells.
	statusLever        // The bridge of a castle falls (castle.go).
	statusFlue         // In a flue (flues.go).
	statusVine         // On a vine (flues.go).
	statusWon          // The level is done. The world does not change anymore.
)

// deathCause is how a life was lost.
type deathCause uint8

const (
	deathHit deathCause = iota
	deathPit
	deathBronze
	deathTime
)

// rng is the random numbers of the world (SplitMix64). It is a value, so a
// clone has its own.
type rng struct{ state uint64 }

func (r *rng) next() uint64 {
	r.state += 0x9e3779b97f4a7c15
	z := r.state
	z = (z ^ z>>30) * 0xbf58476d1ce4e5b9
	z = (z ^ z>>27) * 0x94d049bb133111eb
	return z ^ z>>31
}

// between returns a number from lo to hi, both included.
func (r *rng) between(lo, hi int) int { return lo + int(r.next()%uint64(hi-lo+1)) }

// area is the state of the map or of a room.
type area struct {
	def     *areaDef
	tiles   []tile
	shared  bool // tiles belongs to the level or to a clone too: copy before a change.
	enemies []enemy
	shots   []shot
	items   []item
	lifts   []lift
	bumps   []bump
	many    []manyBrick
	boss    bossState
	loops   [maxLoops]uint8 // Stages of def.loops (castle.go).
}

// setTile changes a tile, on a copy if the tiles are shared.
func (a *area) setTile(col, row int, t tile) {
	if col < 0 || col >= a.def.width || row < 0 || row >= rows {
		return
	}
	if a.shared {
		a.tiles, a.shared = slices.Clone(a.tiles), false
	}
	a.tiles[row*a.def.width+col] = t
}

type chain struct{ n, ticks int }

// world is the state of a level that is played.
type world struct {
	lv     *level
	quest  int
	rng    rng
	areas  []area // areas[0] is the map.
	cur    int    // The area of the player.
	p      player
	ps     playerState
	ticks  int // Ticks that were played, also frozen ones.
	clock  int // Ticks of the current unit of time.
	status status
	wait   int // Free for the current status (flues, vines, the lever).
	freeze int // Ticks for which the world stands still.
	time   int // Units of time that are left.
	scroll int // Left edge of the view in subs.

	trip       trip // Through a flue (flues.go).
	vine       vine // The vine that grows (flues.go).
	warp       int  // World that a won level warps to, or 0.
	chimeChain chain
	end        ending
	events     []event
}

// here returns the area of the player.
func (w *world) here() *area { return &w.areas[w.cur] }

// newWorld returns the start of a level. The same level, seed and actions
// always have the same result.
func newWorld(lv *level, seed uint64, p playerState, quest int) *world {
	w := &world{lv: lv, quest: quest, rng: rng{seed}, ps: p, time: lv.time}
	w.areas = make([]area, len(lv.areas))
	for i, def := range lv.areas {
		a := &w.areas[i]
		*a = area{def: def, tiles: def.tiles, shared: true}
		for _, s := range def.spawns {
			if s.quest2 && quest != 2 {
				continue
			}
			e := w.newEnemy(s)
			w.settle(def, &e)
			a.enemies = append(a.enemies, e)
		}
		for _, d := range def.lifts {
			a.lifts = append(a.lifts, w.newLifts(d)...)
		}
	}
	w.p = newPlayer(lv.start, p.form)
	if m := lv.areas[0]; p.halfway && m.hasHalf {
		w.p = newPlayer(m.halfway, p.form)
		w.setScroll(w.p.x - arrivalLead)
	}
	// An enemy that is in the view from the start is awake.
	w.wake()
	return w
}

// clone returns an independent copy, for the bot. Tiles are shared until one of
// them changes. The events are not copied.
func (w *world) clone() *world {
	c := &world{}
	w.copyInto(c)
	return c
}

// copyInto makes c a copy of w like clone, and reuses the memory of c. Every
// slice of the world and its areas has to be copied here.
func (w *world) copyInto(c *world) {
	areas, events := c.areas, c.events
	*c = *w
	c.events = events[:0]
	c.areas = slices.Grow(areas[:0], len(w.areas))[:len(w.areas)]
	for i := range w.areas {
		src, dst := &w.areas[i], &c.areas[i]
		src.shared = true
		old := *dst
		*dst = *src
		dst.enemies = append(old.enemies[:0], src.enemies...)
		dst.shots = append(old.shots[:0], src.shots...)
		dst.items = append(old.items[:0], src.items...)
		dst.lifts = append(old.lifts[:0], src.lifts...)
		dst.bumps = append(old.bumps[:0], src.bumps...)
		dst.many = append(old.many[:0], src.many...)
	}
}

// emit records an event at a place in subs.
func (w *world) emit(kind eventKind, x, y, a, b int) {
	w.events = append(w.events, event{kind, int32(x / unit), int32(y / unit), int16(a), int16(b)})
}

// tick moves the world forward. The events are valid until the next tick.
func (w *world) tick(in action) []event {
	w.events = w.events[:0]
	if w.status == statusDead || w.status == statusWon {
		return w.events
	}
	w.ticks++
	if w.freeze > 0 {
		w.freeze--
		return w.events
	}
	switch w.status {
	case statusDying:
		w.updateDying()
	case statusRope, statusCount:
		w.updateEnding()
	case statusLever:
		w.updateLever()
	case statusFlue:
		w.updateFlueTravel(in)
	default:
		w.play(in)
	}
	return w.events
}

// play is a normal tick: player, lifts, enemies, things in the air, hits,
// pick-ups, timer, scrolling.
func (w *world) play(in action) {
	if w.chimeChain.ticks > 0 {
		w.chimeChain.ticks--
	}
	w.updatePlayer(in)
	if w.status == statusPlay || w.status == statusVine {
		w.updateLifts()
		w.updateEnemies()
		w.updateShots()
		w.updateItems()
		w.updateBlocks()
		w.updateCastle()
		w.hits()
	}
	if w.status == statusPlay || w.status == statusVine {
		w.pickUps()
	}
	if w.status == statusPlay || w.status == statusVine {
		w.updateTimer()
	}
	w.follow()
	w.compact()
}

// compact drops the enemies, shots and items that are gone.
func (w *world) compact() {
	a := w.here()
	a.enemies = slices.DeleteFunc(a.enemies, func(e enemy) bool { return e.state == stateGone })
	a.shots = slices.DeleteFunc(a.shots, func(s shot) bool { return s.kind == shotGone })
	a.items = slices.DeleteFunc(a.items, func(it item) bool { return it.kind == itemGone })
}

// maxScroll is the scroll at the right end of the area.
func (w *world) maxScroll() int { return max(w.here().def.width-viewTiles, 0) * tileSize }

// setScroll sets the scroll, inside of the area.
func (w *world) setScroll(x int) { w.scroll = min(max(x, 0), w.maxScroll()) }

// follow scrolls to the right when the player is more than 7 tiles from the
// left edge. It never scrolls back.
func (w *world) follow() {
	if s := w.p.x - scrollLead; s > w.scroll {
		w.scroll = max(min(s, w.maxScroll()), w.scroll)
	}
}

// updateTimer counts the units of time.
func (w *world) updateTimer() {
	if w.clock++; w.clock < timerTicks || w.time == 0 {
		return
	}
	w.clock = 0
	w.time--
	switch w.time {
	case hurryTime:
		w.emit(evHurry, w.p.x, w.p.y, 0, 0)
	case 0:
		w.die(deathTime)
	}
}

// timeRunsOut reports whether updateTimer will take the last unit of time in
// this tick. The end of the level does not count then: the life is lost.
func (w *world) timeRunsOut() bool { return w.time == 1 && w.clock+1 >= timerTicks }

// die loses a life. Pits have no stop: the player is gone at once.
func (w *world) die(cause deathCause) {
	if w.status == statusDying || w.status == statusDead {
		return
	}
	w.emit(evLostLife, w.p.midX(), w.p.y, int(cause), 0)
	w.ps.lives--
	w.ps.form = formSmall
	w.p.comet, w.p.safe = 0, 0
	w.p.ducking, w.p.h = false, smallHeight
	if cause == deathPit {
		w.status = statusDead
		return
	}
	w.status, w.freeze = statusDying, deathFreeze
	w.p.vx, w.p.vy = 0, -deathJump
}

// updateDying lets the player fall out of the picture.
func (w *world) updateDying() {
	w.p.y += w.p.vy
	w.p.fall(deathGravity, maxFall)
	if w.p.y-w.p.h > rows*tileSize {
		w.status = statusDead
	}
}

// enterArea puts the player into another area, at a column with the feet on the
// lower edge of a row. Flues, vines and warps use it.
func (w *world) enterArea(index, col, row int) {
	a := w.here()
	a.shots = a.shots[:0]
	w.cur = index
	w.p.x, w.p.y = col*tileSize+(tileSize-w.p.w)/2, (row+1)*tileSize
	w.p.vx, w.p.vy, w.p.onGround, w.p.lift = 0, 0, false, 0
	w.scroll = 0
	w.setScroll(w.p.x - arrivalLead)
	w.wake()
}
