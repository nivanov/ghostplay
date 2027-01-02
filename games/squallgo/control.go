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

import (
	"time"

	gp "github.com/nivanov/ghostplay"
)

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

// control turns keys into the actions of the skiff. With key releases it moves and fires while the
// keys are down. Without them, a direction key starts a run and Space turns steady fire on and off.
// It has no clock: the time is an argument.

const (
	ctlQuiet       = 500 * time.Millisecond // After a new screen, keys do nothing.
	ctlRepeatGap   = 120 * time.Millisecond // A press this soon after the last one is a repeat.
	ctlFirstRepeat = 600 * time.Millisecond // The first repeat can come this long after the press.
	ctlTapping     = 400 * time.Millisecond // Space keeps firing while it is pressed again within this time.
)

var (
	ctlMoveKeys = []gp.KeyboardKey{gp.KeyLeft, gp.KeyLoA, gp.KeyUpA, gp.KeyRight, gp.KeyLoD, gp.KeyUpD}
	// With key releases, a lower case letter is also down with Shift or Caps Lock.
	ctlBoltKeys = [...]gp.KeyboardKey{gp.KeyLoX, gp.KeyUp, gp.KeyLoW}
)

// keyInput is the keyboard in one frame.
type keyInput struct {
	key      gp.KeyboardKey // The key event of the frame, if pressed is true.
	pressed  bool
	releases bool // Whether the terminal reports key releases. isDown and lastDown need it.
	isDown   func(gp.KeyboardKey) bool
	lastDown func(...gp.KeyboardKey) (gp.KeyboardKey, bool)
}

// readKeys returns the keyboard of the current frame.
func readKeys(ctx gp.SceneObjectContext) keyInput {
	ev, ok := ctx.KeyboardEvent()
	return keyInput{ev.Key, ok, ctx.HasKeyReleases(), ctx.IsKeyDown, ctx.LastKeyDown}
}

type control struct {
	quietUntil time.Time
	releases   bool // The mode of the last frame.

	dir  int
	fire bool // Held fire, or steady fire in the fallback.
	bolt bool // Waits for the next tick.

	wasDown [len(ctlBoltKeys)]bool // Bolt keys, with key releases.

	// The last key event without key releases, to find the repeats of a held key.
	last             gp.KeyboardKey
	pressAt, eventAt time.Time
	repeating        bool
}

// newControl returns the control of a new screen.
func newControl(now time.Time) *control {
	c := &control{}
	c.resetKeys(now)
	return c
}

// resetKeys is for a new screen and for the end of a pause. The skiff stands, steady fire ends, and
// keys that are still held from before do nothing for half a second.
func (c *control) resetKeys(now time.Time) {
	c.quietUntil = now.Add(ctlQuiet)
	c.dir, c.fire, c.bolt = 0, false, false
}

// held reports whether the keys work with releases. The title shows the keys of this mode.
func (c *control) held() bool { return c.releases }

// frame reads the keys. Call it once in each frame, before the ticks.
func (c *control) frame(now time.Time, in keyInput) {
	quiet := now.Before(c.quietUntil)
	if in.releases != c.releases {
		c.releases = in.releases
		c.dir, c.fire = 0, false
		// A bolt key that started a bolt in the fallback and is still down must not start another.
		for i, key := range ctlBoltKeys {
			c.wasDown[i] = in.releases && ctlLower(c.last) == key && in.isDown(key)
		}
	}
	if in.releases {
		c.heldFrame(quiet, in)
	} else if in.pressed {
		c.pressFrame(now, quiet, in.key)
	}
}

func (c *control) heldFrame(quiet bool, in keyInput) {
	for i, key := range ctlBoltKeys {
		down := in.isDown(key)
		c.bolt = c.bolt || down && !c.wasDown[i] && !quiet
		c.wasDown[i] = down
	}
	c.dir, c.fire = 0, false
	if quiet {
		return
	}
	if key, ok := in.lastDown(ctlMoveKeys...); ok {
		c.dir = ctlDirection(key)
	}
	c.fire = in.isDown(gp.KeySpace)
}

// pressFrame handles a key event without key releases.
func (c *control) pressFrame(now time.Time, quiet bool, key gp.KeyboardKey) {
	// A terminal only repeats the key that was pressed last, so another key is always a new press.
	repeat := ctlLower(key) == ctlLower(c.last) &&
		(now.Sub(c.eventAt) < ctlRepeatGap || !c.repeating && now.Sub(c.pressAt) <= ctlFirstRepeat)
	tapping := ctlLower(key) == ctlLower(c.last) && now.Sub(c.eventAt) < ctlTapping
	c.last, c.eventAt, c.repeating = key, now, repeat
	if !repeat {
		c.pressAt = now
	}
	if quiet {
		return
	}
	switch ctlLower(key) {
	case gp.KeySpace:
		// Somebody who taps Space wants to fire, and not to stop with every other tap.
		if !repeat && !(c.fire && tapping) {
			c.fire = !c.fire
		}
	case gp.KeyLoX, gp.KeyLoW, gp.KeyUp:
		c.bolt = c.bolt || !repeat
	case gp.KeyDown, gp.KeyLoS:
		c.dir = 0
	default:
		if dir := ctlDirection(key); dir != 0 {
			c.dir = dir
		}
	}
}

// action returns what the player does in the next tick. A press of a bolt key is in one tick only,
// the first one after it, also if some frames have no tick.
func (c *control) action() action {
	a := action{dir: c.dir, fire: c.fire, bolt: c.bolt}
	c.bolt = false
	return a
}

// ctlDirection returns -1 for left, 1 for right and 0 for other keys.
func ctlDirection(key gp.KeyboardKey) int {
	switch key {
	case gp.KeyLeft, gp.KeyLoA, gp.KeyUpA:
		return -1
	case gp.KeyRight, gp.KeyLoD, gp.KeyUpD:
		return 1
	}
	return 0
}

// ctlLower returns the lower case of the letters that the game uses.
func ctlLower(key gp.KeyboardKey) gp.KeyboardKey {
	switch key {
	case gp.KeyUpA:
		return gp.KeyLoA
	case gp.KeyUpD:
		return gp.KeyLoD
	case gp.KeyUpS:
		return gp.KeyLoS
	case gp.KeyUpW:
		return gp.KeyLoW
	case gp.KeyUpX:
		return gp.KeyLoX
	}
	return key
}
