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

// Bridge, lever and loops of the castles.

// maxLoops is the highest number of loops in an area.
const maxLoops = 8

// The stages of a loop for the player.
const (
	loopAhead  uint8 = iota // Not yet at <from>.
	loopInside              // Past <from>, no way chosen.
	loopRight               // The right way was chosen.
	loopWrong               // A wrong way was chosen.
	loopDone                // Left on the right way.
)

// updateCastle is called in each tick of play, after the things in the air and
// before the hits: loops, lamps and rings from outside of the view.
func (w *world) updateCastle() {
	w.updateLoops()
	if b := &w.here().boss; b.lamps > 0 {
		b.lamps--
	}
	w.ringsFromOutside()
}

// updateLoops follows the player through the parts that come again.
func (w *world) updateLoops() {
	a := w.here()
	for i, l := range a.def.loops {
		stage, mid := &a.loops[i], w.p.midX()
		if *stage == loopDone {
			continue
		}
		// A player who goes back chooses again.
		if (*stage == loopRight || *stage == loopWrong) && mid < l.check*tileSize {
			*stage = loopInside
		}
		if mid < l.from*tileSize {
			*stage = loopAhead
			continue
		}
		if *stage == loopAhead {
			*stage = loopInside
			if l.notes != nil {
				w.emit(evDoorNote, mid, w.p.y, l.notes[l.right], 0)
			}
		}
		if *stage == loopInside && mid >= l.check*tileSize {
			way := wayOf(l.ways, (w.p.y-1)>>16)
			note, kind := 0, evLoopRight
			*stage = loopRight
			if l.notes != nil {
				note = l.notes[way]
			}
			if way != l.right {
				kind, *stage = evLoopWrong, loopWrong
			}
			w.emit(kind, mid, w.p.y, note, 0)
		}
		if mid < l.to*tileSize {
			continue
		}
		switch *stage {
		case loopRight:
			*stage = loopDone
		case loopWrong:
			*stage = loopAhead
			w.setBack(l.to - l.from)
		}
	}
}

// wayOf returns the way with the row, or the nearest one.
func wayOf(ways [][2]int, row int) int {
	best, dist := 0, rows
	for i, r := range ways {
		if d := max(r[0]-row, row-r[1], 0); d < dist {
			best, dist = i, d
		}
	}
	return best
}

// setBack moves the player, the view and everything around back by a number of
// columns, so that the same part comes again. Nothing moves in the view. The
// enemies that are still asleep after it are taken from the map again, so that
// the part ahead is as new and nothing piles up. A Warden stays on its bridge.
//
// The map has to look the same around <from> and around <to>, from 7 columns
// before to 9 after, and <from> is at least 7.
func (w *world) setBack(cols int) {
	a, d := w.here(), cols*tileSize
	w.p.x -= d
	w.p.lift = 0
	w.setScroll(w.scroll - d)
	es := a.enemies[:0]
	for _, e := range a.enemies {
		if e.kind != enemyWarden {
			e.x -= d
			e.homeX -= d
			if e.state == stateAsleep || e.x-w.scroll >= wakeDistance {
				continue
			}
		}
		es = append(es, e)
	}
	a.enemies = es
	for _, s := range a.def.spawns {
		if s.kind == enemyWarden || s.quest2 && w.quest != 2 {
			continue
		}
		if e := w.newEnemy(s); e.x-w.scroll >= wakeDistance {
			w.settle(a.def, &e)
			a.enemies = append(a.enemies, e)
		}
	}
	for i := range a.shots {
		a.shots[i].x -= d
	}
	for i := range a.items {
		a.items[i].x -= d
	}
	a.bumps = a.bumps[:0]
	w.emit(evLoopBack, w.p.midX(), w.p.y, 0, cols)
}

// pullLever is the touch of the lever. The bridge falls in updateLever, and
// then the level is won.
func (w *world) pullLever(col, row int) {
	a := w.here()
	a.shots = a.shots[:0]
	a.boss = bossState{revealed: a.boss.revealed}
	w.status, w.wait = statusLever, 0
	w.p.vx, w.p.vy, w.p.comet = 0, 0, 0
	w.emit(evLever, col*tileSize, row*tileSize, 0, 0)
}

// bridgeEnd returns the rightmost column of the bridge that still has a tile.
func (a *area) bridgeEnd() (col int, ok bool) {
	br := a.def.bridge
	for col = br.col + br.width - 1; col >= br.col; col-- {
		if a.tileAt(col, br.row) != tileAir {
			return col, true
		}
	}
	return 0, false
}

// updateLever is a tick of statusLever: the bridge opens tile by tile from the
// right, the Warden falls, the freed bell rings, and then the time is counted
// as after the bell rope.
func (w *world) updateLever() {
	a, p := w.here(), &w.p
	br := a.def.bridge
	// A player who is still in the air comes down, but not with the bridge.
	over := br.width > 0 && p.midX() >= br.col*tileSize && p.midX() < (br.col+br.width)*tileSize
	if !over && !a.supported(&p.body) && p.y-p.h < rows*tileSize {
		if landed, _ := a.moveY(&p.body); landed {
			p.onGround = true
		} else {
			p.fall(deathGravity, maxFall)
		}
	}
	if col, ok := a.bridgeEnd(); ok {
		if w.wait++; w.wait >= bridgeTileTicks {
			w.wait = 0
			a.setTile(col, br.row, tileAir)
			w.emit(evBridgeTile, col*tileSize, br.row*tileSize, 0, 0)
		}
		return
	}
	if w.dropWarden() {
		return
	}
	if !a.boss.freed {
		a.boss.freed, w.wait = true, wonTicks
		w.emit(evBellFree, p.midX(), p.y, w.lv.world, 0)
		return
	}
	if w.wait--; w.wait <= 0 {
		w.status, w.end = statusCount, ending{}
	}
}

// dropWarden lets the Warden fall without the bridge. It returns false when no
// Warden is left to fall.
func (w *world) dropWarden() bool {
	a, falling := w.here(), false
	surface := (a.def.bridge.row + 1) * tileSize
	for i := range a.enemies {
		e := &a.enemies[i]
		if e.kind != enemyWarden || e.state == stateGone {
			continue
		}
		if e.state != stateFlipped {
			e.state, e.vx, e.vy = stateFlipped, 0, 0
			w.emit(evWardenFall, e.midX(), e.y, 0, 0)
		}
		before := e.y
		e.x += e.vx
		e.y += e.vy
		e.fall(enemyGravity, enemyMaxFall)
		if a.def.bridge.width > 0 && before < surface && e.y >= surface {
			w.emit(evSplash, e.midX(), surface, 0, 0)
		}
		if e.y-e.h > rows*tileSize {
			e.state = stateGone
		} else {
			falling = true
		}
	}
	return falling
}
