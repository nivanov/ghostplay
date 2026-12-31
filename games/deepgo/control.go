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

import "time"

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

const (
	turnTicks = 6                      // How long an early turn is kept.
	repeatGap = 120 * time.Millisecond // Events of a key that are closer together are repeats of the terminal.
	firstGap  = 600 * time.Millisecond // The first repeat of a held key can come this long after the press.
)

// control turns key events into the actions of the player. A terminal reports no key releases, so the player
// keeps moving until another key is pressed. control has no clock, so the key code gets the time.
type control struct {
	want    dir // Where the player goes, or dirNone.
	next    dir // An early turn that waits for the next cell.
	nextTTL int // Ticks for which next is still kept.

	isThrow bool // A throw waits for the next cell.
	giveUp  bool

	last      dir // The direction key of the last event, or dirNone after another key.
	pressedAt time.Time
	lastAt    time.Time
	isHeld    bool // Whether the last key has repeated.
}

// press handles a direction key.
func (c *control) press(d dir, now time.Time) {
	if d == c.last {
		isRepeat := now.Sub(c.lastAt) < repeatGap || !c.isHeld && now.Sub(c.pressedAt) <= firstGap
		c.lastAt = now
		if isRepeat {
			c.isHeld = true
			return
		}
	}
	// The same key again stops, if the player still goes this way or will.
	isStop := d == c.last && d == c.heading()
	c.last, c.pressedAt, c.lastAt, c.isHeld = d, now, now, false
	if isStop {
		c.want, c.next = dirNone, dirNone
		return
	}
	c.next, c.nextTTL = d, turnTicks
}

// heading returns where the player goes after the next cell.
func (c *control) heading() dir {
	if c.next != dirNone {
		return c.next
	}
	return c.want
}

// throw keeps a throw until the next cell. It doesn't stop the player.
func (c *control) throw() {
	c.isThrow = true
	c.last = dirNone
}

// stop stops the player at the next cell.
func (c *control) stop() {
	c.want, c.next, c.last = dirNone, dirNone, dirNone
}

// surrender gives up a life in the next tick.
func (c *control) surrender() {
	c.giveUp = true
	c.last = dirNone
}

// reset forgets all that the player wanted to do.
func (c *control) reset() { *c = control{} }

// action returns the action for the next tick of the world. It has to be called once for each tick.
func (c *control) action(w *world) action {
	if c.giveUp {
		c.giveUp = false
		return action{giveUp: true}
	}
	if !w.canAct() {
		if c.next != dirNone {
			if c.nextTTL--; c.nextTTL <= 0 {
				c.next = dirNone
			}
		}
		return action{}
	}

	var a action
	turned := c.next != dirNone
	if turned {
		c.want, c.next = c.next, dirNone
	}
	if c.isThrow {
		c.isThrow = false
		if w.lantern.state == lanternHeld {
			a.isThrow = true
			if turned {
				a.dir = c.want
			}
			return a
		}
	}
	a.dir = c.want
	// The player looks at what is in the way, and stops there.
	// The next step starts where the current one ends.
	if a.dir != dirNone && !canEnter(w, w.player.to.step(a.dir)) {
		c.want = dirNone
	}
	return a
}

// canEnter reports whether the player can go or dig into a cell.
func canEnter(w *world, p pos) bool {
	if p.x < 0 || p.y < 0 || p.x >= roundW || p.y >= roundH {
		return false
	}
	c := w.at(p)
	return c.isOpen() || c.isDiggable()
}
