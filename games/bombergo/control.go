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

// control turns key presses into moves. A terminal doesn't report when a key is released, so a key starts a run
// that goes on until something ends it. It has no clock, and only looks at the world.
type control struct {
	run  direction // Where the player runs, or dirNone.
	turn direction // The turn that they take as soon as the way is free, or dirNone.
	look direction // Where they look in the next tick without moving.

	bomb, detonate, throw bool // These wait for the next tick.
}

// press handles a direction key.
func (c *control) press(d direction, w *world) {
	switch {
	case c.run == dirNone:
		if w.canMove(d) {
			c.run = d
		} else {
			c.look = d
		}
	case d == c.run:
		c.turn = dirNone
	case d == c.run.opposite():
		c.run, c.turn = d, dirNone
	default:
		c.turn = d
	}
}

// stop ends the run at once.
func (c *control) stop() { c.run, c.turn, c.look = dirNone, dirNone, dirNone }

// reset forgets everything.
func (c *control) reset() { *c = control{} }

// next returns what the player does in the next tick.
func (c *control) next(w *world) move {
	if c.turn != dirNone && w.canTurn(c.turn) {
		c.run, c.turn = c.turn, dirNone
	}
	if c.run != dirNone && !w.canMove(c.run) {
		c.look = c.run
		c.run, c.turn = dirNone, dirNone
	}
	in := move{dir: c.run, look: c.look, bomb: c.bomb, detonate: c.detonate, throw: c.throw}
	c.look, c.bomb, c.detonate, c.throw = dirNone, false, false, false
	return in
}
