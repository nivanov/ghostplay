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

// player is the actor that the user controls.
type player struct {
	actor
	want direction // The last direction key. If the player can't go there, it stands still.
	aim  direction // Where the player shoots or will shoot in the next cell, or dirNone.
	shot int       // Ticks since the start of the shot, or 0.

	lastShot direction // The direction of the last shot, or dirNone.
	readyAt  int       // The first tick in which the player can shoot in that direction again.
}

const (
	shotTicks       = 4  // How long the player stands still for a shot.
	shotBulletTicks = 2  // When the bullet appears.
	reloadTicks     = 27 // Time between two shots in a row in the same direction: 1.5 seconds at normal speed.
)

func (p *player) pose() pose {
	if p.shot > 0 {
		return poseShoot
	}
	return p.actor.pose()
}

// stop deletes the direction. The player still moves on to the next cell.
func (p *player) stop() { p.want = dirNone }

// movePlayer moves the player by one step or continues a shot.
func (w *world) movePlayer(in action) {
	p := &w.player
	if 0 < p.shot && p.shot < shotTicks {
		if p.shot++; p.shot == shotBulletTicks {
			w.fire()
		}
		aim := p.aim
		if w.control(in); p.aim != aim { // A shot to the other side doesn't wait for the end of this one.
			w.startShot()
		}
		return
	}
	if p.shot == shotTicks {
		p.shot, p.aim = 0, dirNone
	}
	if p.falling && p.isAligned() && !w.canFall(p.x(), p.y(), true) {
		p.falling = false
		p.dir = dirNone
		w.addEvent(evLand, p.x(), p.y())
	}
	if !p.falling {
		w.control(in)
		switch {
		case !p.isAligned():
		case p.aim != dirNone: // Also over a gap.
			w.startShot()
		default:
			w.startMove()
		}
	}
	p.step()
	if p.isAligned() && (p.dir == dirLeft || p.dir == dirRight) && p.want == p.dir && w.isAtLadder(p.x(), p.y()) {
		p.stop() // The same key again goes on past the ladder.
	}
}

// startShot starts the shot in the direction of p.aim.
func (w *world) startShot() {
	p := &w.player
	p.shot = 1
	p.dir, p.last = dirNone, p.aim
	p.lastShot, p.readyAt = p.aim, w.ticks+reloadTicks
}

// canShoot reports whether a shot can start. Only a second shot in the same direction has to wait.
func (w *world) canShoot(d direction) bool {
	return d != w.player.lastShot || w.ticks >= w.player.readyAt
}

// fire adds the bullet in the player's cell on the side of the shot.
func (w *world) fire() {
	p := &w.player
	x := p.x()
	if p.aim == dirRight {
		x++
	}
	for i := range w.bullets {
		if b := &w.bullets[i]; b.dir == dirNone {
			// The bullet doesn't move in this tick.
			*b = bullet{x: x, y: p.y(), dir: p.aim, wait: bulletTicks + 1}
			w.addEvent(evShot, x, p.y())
			return
		}
	}
}

// control handles a key.
func (w *world) control(in action) {
	p := &w.player
	switch in {
	case actLeft:
		p.turn(dirLeft)
	case actRight:
		p.turn(dirRight)
	case actUp:
		p.turn(dirUp)
	case actDown:
		p.turn(dirDown)
	case actStop:
		p.stop()
	case actShootLeft:
		w.shoot(dirLeft)
	case actShootRight:
		w.shoot(dirRight)
	}
}

// shoot handles a shooting key. The shot starts in the next cell if the player is between two. The key is
// ignored if the last shot was in the same direction and less than reloadTicks ago.
func (w *world) shoot(d direction) {
	if p := &w.player; w.canShoot(d) {
		p.stop()
		p.aim = d
	}
}

// turn handles a direction key. Between two cells the player can only turn back, and everything else has
// to wait for the next cell.
func (p *player) turn(d direction) {
	p.want = d
	if !p.isAligned() && d == p.dir.opposite() {
		p.dir = d
	}
}

// startMove starts the next move of a player who is aligned and not falling.
func (w *world) startMove() {
	p := &w.player
	x, y := p.x(), p.y()
	if w.canFall(x, y, false) {
		p.stop()
		p.falling = true
		p.dir = dirDown
		w.addEvent(evFall, x, y)
		return
	}
	p.dir = w.route(x, y, p.want)
	if p.dir == dirNone && p.want == dirDown && w.canDrop(x, y) {
		p.dir = dirDown // The fall starts in the next cell.
	}
}
