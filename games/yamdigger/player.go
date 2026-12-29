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
	want direction // The last direction key. It is kept until the player can go there.
	cur  direction // Where the player goes until then.
}

// stop deletes the directions. The player still moves on to the next cell.
func (p *player) stop() { p.want, p.cur = dirNone, dirNone }

// movePlayer moves the player by one step.
func (w *world) movePlayer(in action) {
	p := &w.player
	if p.falling && p.isAligned() && !w.canFall(p.x(), p.y(), true) {
		p.falling = false
		p.dir = dirNone
		w.addEvent(evLand, p.x(), p.y())
	}
	if !p.falling {
		p.control(in)
		if p.isAligned() {
			w.startMove()
		}
	}
	p.step()
}

// control handles a key.
func (p *player) control(in action) {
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
	}
}

// turn handles a direction key. Between two cells the player can only turn back, and everything else has
// to wait for the next cell.
func (p *player) turn(d direction) {
	p.want = d
	if !p.isAligned() && d == p.dir.opposite() {
		p.dir, p.cur = d, d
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
	if d := w.route(x, y, p.want); d != dirNone {
		p.cur = p.want
		p.dir = d
		return
	}
	p.dir = w.route(x, y, p.cur)
	if p.dir == dirNone {
		p.cur = dirNone
	}
}
