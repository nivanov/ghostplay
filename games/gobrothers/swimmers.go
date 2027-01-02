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

// Lamp jellies and darts.

// updateJelly sinks, then pushes itself diagonally up toward the player.
// e.phase is 1 while it pushes.
func (w *world) updateJelly(e *enemy) {
	a := w.here()
	e.clock++
	if e.phase == 0 {
		e.vx, e.vy = 0, jellySink
		landed, _ := a.moveY(&e.body)
		if landed || e.y >= rows*tileSize || e.clock >= jellySinkMin && e.y >= w.p.y {
			e.y = min(e.y, rows*tileSize)
			e.phase, e.clock = 1, 0
			e.dir = 1
			if w.p.midX() < e.midX() {
				e.dir = -1
			}
			w.emit(evJelly, e.midX(), e.y, 0, 0)
		}
		return
	}
	e.vx, e.vy = e.dir*jellyPush, -jellyPush
	a.moveX(&e.body)
	// It stays below the surface, which is lower in a pool.
	if top := a.def.surfaceOver(e.midX()>>16) * tileSize; e.y-e.h+e.vy < top {
		e.vy = min(top+e.h-e.y, 0)
	}
	a.moveY(&e.body)
	if e.clock >= jellyPushTicks {
		e.phase, e.clock = 0, 0
	}
}

// surfaceOver returns the row of the water surface in a column.
func (d *areaDef) surfaceOver(col int) int {
	if d.kind != kindWater {
		for _, w := range d.waters {
			if col >= w.from && col <= w.to {
				return max(w.row, surfaceRow)
			}
		}
	}
	return surfaceRow
}

// updateDart swims straight ahead and up and down by 8 units. One that leaps
// jumps out of the water below the level instead.
func (w *world) updateDart(e *enemy) {
	speed := dartSlate
	if e.kind == enemyDartAmber {
		speed = dartAmber
	}
	if e.leaps {
		w.updateLeap(e, speed)
		return
	}
	e.phase = (e.phase + 1) % dartWaveTicks
	// A dart in a pool turns at its sides, so that it doesn't fly on through
	// the air and the walls. In a water level the water has no sides.
	if a := w.here(); a.def.kind != kindWater {
		col := (e.midX() + e.dir*(e.w/2+speed)) >> 16
		if !a.def.waterAt(col, (e.homeY-1)>>16) || a.tileAt(col, (e.homeY-1)>>16).solid() {
			e.dir = -e.dir
		}
	}
	e.vx = e.dir * speed
	e.x += e.vx
	y := e.homeY + dartWave*sine(e.phase*360/dartWaveTicks)/sineOne
	e.vy = y - e.y
	e.y = y
}

// updateLeap is a dart that jumps in an arc. Its start is the highest point.
// e.phase is 1 in the air and e.clock counts from jump to jump.
func (w *world) updateLeap(e *enemy, speed int) {
	rest := rows*tileSize + e.h
	e.clock++
	if e.phase == 0 {
		if e.clock >= leapPeriod {
			e.phase, e.clock = 1, 0
			e.vx, e.vy = e.dir*speed, -jumpTo(rest-e.homeY, leapGravity)
		}
		return
	}
	e.x += e.vx
	e.y += e.vy
	e.vy += leapGravity
	if e.vy > 0 && e.y >= rest {
		e.phase, e.x, e.y, e.vx, e.vy = 0, e.homeX, rest, 0, 0
	}
}
