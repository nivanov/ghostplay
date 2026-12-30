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
	maxSteps  = 2                      // How many steps can wait for a tick.
	pushTicks = 8                      // How long a step tries to push a boulder.
	holdGap   = 110 * time.Millisecond // Two events of a key that are closer together mean that it is held.
	holdEnd   = 120 * time.Millisecond // Without an event for this long, the key isn't held anymore.
	repeatGap = 50 * time.Millisecond  // Nobody presses a key twice as fast as this. It is the terminal.
)

// control turns key events into the actions of the player. A terminal reports no key releases, and it repeats
// a key that is held down only after about 0.4 seconds. control has no clock, so all functions get the time.
type control struct {
	isRun bool // A key starts a run, see [control.next]. Otherwise it is one step.

	steps    []action // Those that wait. They all are the same.
	last     action   // Of the last event.
	lastAt   time.Time
	isHeld   bool
	run      action // The dirNone action if the player doesn't run.
	pushes   int    // How often the current step or run has tried to push.
	snapNext bool   // The next direction is a snap.
}

// press handles a direction key.
func (c *control) press(a action, now time.Time) {
	if c.snapNext {
		a.isSnap = true
		c.snapNext = false
	}
	gap := now.Sub(c.lastAt)
	isSame := a == c.last
	c.last, c.lastAt = a, now

	if c.isRun && !a.isSnap {
		c.steps, c.isHeld = c.steps[:0], false
		if a != c.run {
			c.run, c.pushes = a, 0
		}
		return
	}
	c.run = action{}
	switch {
	case !isSame:
		c.steps, c.isHeld, c.pushes = append(c.steps[:0], a), false, 0
	case gap > holdGap:
		c.isHeld = false
		c.addStep(a)
	case c.isHeld:
		c.steps = c.steps[:0]
	default:
		c.isHeld = true
		if gap > repeatGap {
			c.addStep(a)
		}
	}
}

func (c *control) addStep(a action) {
	if len(c.steps) < maxSteps {
		c.steps = append(c.steps, a)
	}
}

// snap makes the next direction a snap.
func (c *control) snap() { c.snapNext = true }

// stop forgets everything that the player wanted to do.
func (c *control) stop() { *c = control{isRun: c.isRun, steps: c.steps[:0]} }

// toggle switches between step mode and run mode.
func (c *control) toggle() {
	c.stop()
	c.isRun = !c.isRun
}

// next returns the action for the next tick of the world.
//
// In step mode this is a step that waits. If a key is held, there is a step in each tick. In run mode the
// player goes on until the way is blocked. A step or run against a boulder tries for some ticks to push it.
func (c *control) next(now time.Time, w *world) action {
	if c.isHeld && now.Sub(c.lastAt) >= holdEnd {
		c.isHeld = false
	}
	if w.cells[w.player] != elPlayer {
		return action{} // Not born yet, or dead.
	}
	if c.pushes > 0 && w.hasPushed() {
		c.pushes = 0
		c.dropStep()
	}
	if c.run.dir != dirNone {
		return c.nextOfRun(w)
	}

	a := c.last
	switch {
	case len(c.steps) > 0:
		a = c.steps[0]
	case !c.isHeld:
		c.pushes = 0
		return action{}
	}
	if isBoulderAhead(w, a) && !c.isHeld {
		if c.pushes++; c.pushes <= pushTicks {
			return a
		}
		// The boulder doesn't move.
		c.pushes = 0
		c.dropStep()
		return action{}
	}
	c.pushes = 0
	c.dropStep()
	return a
}

func (c *control) nextOfRun(w *world) action {
	switch e := w.at(w.player + c.run.dir.step()); {
	case isBoulderAhead(w, c.run):
		if c.pushes++; c.pushes <= pushTicks {
			return c.run
		}
	case e == elSpace || e == elDirt || e == elDiamond || e == elExitOpen:
		c.pushes = 0
		return c.run
	}
	c.run, c.pushes = action{}, 0
	return action{}
}

func (c *control) dropStep() {
	if len(c.steps) > 0 {
		c.steps = c.steps[:copy(c.steps, c.steps[1:])]
	}
}

// isBoulderAhead reports whether the action is against a boulder that could be pushed.
func isBoulderAhead(w *world, a action) bool {
	return a.dir.isHorizontal() && w.at(w.player+a.dir.step()) == elBoulder
}
