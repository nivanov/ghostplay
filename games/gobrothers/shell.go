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

// curl turns a Roly or a beetle into a shell.
func (w *world) curl(e *enemy) {
	e.state, e.timer, e.vx, e.grace = stateShell, shellCurlTicks, 0, shellGraceTicks
	w.emit(evCurl, e.midX(), e.y, int(e.kind), 0)
}

// kick sends a shell away from the player.
func (w *world) kick(e *enemy) {
	dir := 1
	if w.p.midX() > e.midX() {
		dir = -1
	}
	e.state, e.dir, e.grace, e.n = stateKicked, dir, shellGraceTicks, shellSeries
	w.emit(evKick, e.midX(), e.y, dir, 0)
}

// stopShell stops a kicked shell.
func (w *world) stopShell(e *enemy) {
	e.state, e.timer, e.vx, e.grace = stateShell, shellCurlTicks, 0, shellGraceTicks
	w.emit(evShellStop, e.midX(), e.y, int(e.kind), 0)
}

// updateShell moves a shell. A still one uncurls, a kicked one turns at walls
// and hits the blocks at its sides.
func (w *world) updateShell(e *enemy) {
	a := w.here()
	e.vx = 0
	if e.state == stateShell {
		if e.timer--; e.timer <= 0 {
			e.state = stateWalking
			w.emit(evUncurl, e.midX(), e.y, int(e.kind), 0)
		}
	} else {
		e.vx = e.dir * shellSpeed
		if col, hit := a.moveX(&e.body); hit {
			e.dir = -e.dir
			w.emit(evShellWall, e.midX(), e.y, e.dir, 0)
			if row := (e.y - 1) >> 16; a.tileAt(col, row).bumps() {
				w.hitBlock(col, row, true)
			}
		}
	}
	if !a.supported(&e.body) {
		if landed, _ := a.moveY(&e.body); !landed {
			e.fall(enemyGravity, enemyMaxFall)
		}
	}
}

// shellHits kills the enemies that a kicked shell meets.
func (w *world) shellHits(i int) {
	es := w.here().enemies
	s := &es[i]
	for j := range es {
		e := &es[j]
		if j == i || !e.alive() || !e.info().flips || !s.overlaps(&e.body) {
			continue
		}
		both := e.state == stateKicked
		w.flip(e, s.dir)
		w.addSeries(s.n, e.midX(), e.y-e.h)
		s.n++
		if both {
			w.flip(s, -s.dir)
			return
		}
	}
}
