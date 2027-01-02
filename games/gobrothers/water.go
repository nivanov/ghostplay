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

// Swimming and currents. A map of kind water is water everywhere, other areas
// have water where a "water:" line says so. The player is in the water when
// the middle of their box is.

// inWater reports whether the middle of the body is in the water.
func (a *area) inWater(b *body) bool {
	return a.def.waterAt(b.midX()>>16, (b.y-b.h/2)>>16)
}

// inCurrent reports whether the middle of the body is above a current.
func (a *area) inCurrent(b *body) bool {
	col := b.midX() >> 16
	for _, c := range a.def.currents {
		if col >= c.col && col < c.col+c.width {
			return true
		}
	}
	return false
}

// swimming reports whether the player is in the water. When it is true,
// updatePlayer calls swim instead of walkAndJump.
func (w *world) swimming() bool { return w.here().inWater(&w.p.body) }

// swim moves the player in the water. pressed is a new press of jump. Each
// press is a stroke, and running has no effect.
func (w *world) swim(in action, pressed bool) {
	p := &w.p
	p.early, p.late, p.runKeep = 0, 0, 0
	if p.onGround {
		w.duckOrStand(in)
		w.steerOnGround(action{dir: in.dir})
	} else if in.dir != 0 {
		p.dir = in.dir
		p.vx += in.dir * walkAccel
	}
	p.vx = min(max(p.vx, -swimSpeed), swimSpeed)
	if pressed {
		if p.ducking && w.canStand() {
			w.setDucking(false)
		}
		p.vy, p.onGround, p.skidding, p.lift = -strokeSpeed, false, false, 0
		p.jump, p.airMax = 0, walkSpeed
		w.emit(evSwim, p.midX(), p.y, 0, 0)
	}
	w.movePlayerX()
	if p.onGround && !w.supported() {
		p.onGround, p.vy, p.lift = false, 0, 0
	}
	if p.onGround {
		return
	}
	// The surface: the head does not go above row 1.
	if p.vy < 0 {
		p.vy = max(p.vy, min(surfaceRow*tileSize+p.h-p.y, 0))
	}
	w.movePlayerY()
	if p.onGround {
		return
	}
	gravity := swimGravity
	if in.jump {
		gravity = swimGravityHeld
	}
	if w.here().inCurrent(&p.body) {
		gravity += currentPull
	}
	p.fall(gravity, sinkSpeed)
}

// crossSurface is the way into or out of a part of water. A player who rises
// out of it with jump held gets the speed of a standing jump, so that they can
// get onto the bank.
func (w *world) crossSurface(in action, into bool) {
	p := &w.p
	w.emit(evSplash, p.midX(), p.y, 0, 0)
	switch {
	case into:
		p.vx = min(max(p.vx, -swimSpeed), swimSpeed)
		p.vy, p.skidding = min(p.vy, sinkSpeed), false
	case p.vy < 0 && in.jump:
		p.jump, p.airMax = 0, walkSpeed
		p.vy = -jumpClasses[0].speed
	}
}
