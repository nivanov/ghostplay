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

// Turns keys into the actions of the ticks. There are two modes. With key
// releases, the state of the keys is read directly. Without them (the
// fallback), keys latch: a direction starts a walk that goes on.
//
// The time is an argument, and nothing of the engine is used but the key names,
// so tests can drive it.

const (
	repeatGap    = 120 * time.Millisecond // Events nearer than this are repeats.
	firstRepeat  = 600 * time.Millisecond // The first repeat can take this long.
	ignoreAfter  = 500 * time.Millisecond // Held keys from the last screen.
	heldJump     = 60                     // Ticks of a jump in the fallback.
	shortJump    = 6                      // Ticks of the short jump of C.
	runPulseSize = 2
)

// keyState is what the controls ask about keys. gp.SceneObjectContext has it.
type keyState interface {
	HasKeyReleases() bool
	IsKeyDown(gp.KeyboardKey) bool
	LastKeyDown(...gp.KeyboardKey) (gp.KeyboardKey, bool)
}

// button is a thing a key does.
type button uint8

const (
	btnNone button = iota
	btnLeft
	btnRight
	btnDown
	btnUp
	btnJump
	btnShort // The short jump of the fallback.
	btnRun
	btnCount
)

// buttonKeys are the keys of each button. Both cases of a letter are listed,
// because a terminal reports them as different keys.
var buttonKeys = [btnCount][]gp.KeyboardKey{
	btnLeft:  {gp.KeyLeft, gp.KeyLoA, gp.KeyUpA},
	btnRight: {gp.KeyRight, gp.KeyLoD, gp.KeyUpD},
	btnDown:  {gp.KeyDown, gp.KeyLoS, gp.KeyUpS},
	btnUp:    {gp.KeyUp, gp.KeyLoW, gp.KeyUpW},
	btnJump:  {gp.KeySpace, gp.KeyLoZ, gp.KeyUpZ, gp.KeyLoK, gp.KeyUpK},
	btnShort: {gp.KeyLoC, gp.KeyUpC},
	btnRun:   {gp.KeyLoX, gp.KeyUpX, gp.KeyLoJ, gp.KeyUpJ},
}

// buttonOf returns the button of a key.
func buttonOf(key gp.KeyboardKey) button {
	for b, keys := range buttonKeys {
		for _, k := range keys {
			if k == key {
				return button(b)
			}
		}
	}
	return btnNone
}

// upperKeys maps the upper case of a letter to the lower one, so that Shift does
// not make a repeat look like a new press.
var upperKeys = map[gp.KeyboardKey]gp.KeyboardKey{
	gp.KeyUpA: gp.KeyLoA, gp.KeyUpC: gp.KeyLoC, gp.KeyUpD: gp.KeyLoD, gp.KeyUpJ: gp.KeyLoJ,
	gp.KeyUpK: gp.KeyLoK, gp.KeyUpS: gp.KeyLoS, gp.KeyUpW: gp.KeyLoW, gp.KeyUpX: gp.KeyLoX,
	gp.KeyUpZ: gp.KeyLoZ,
}

func lower(key gp.KeyboardKey) gp.KeyboardKey {
	if l, ok := upperKeys[key]; ok {
		return l
	}
	return key
}

// control holds the state of the keys between frames.
type control struct {
	start    time.Time // Of the screen.
	fresh    bool      // The next frame is the first one of the screen.
	releases bool      // The mode of the last frame.

	// Held keys: buttons that were down when the screen started.
	blocked [btnCount]bool

	// The fallback.
	dir       int
	running   bool
	duck      bool
	climb     bool
	jumpLeft  int  // Ticks for which jump stays down.
	jumpGap   bool // One tick without jump, so that a new press is seen.
	runPulse  int
	last      gp.KeyboardKey
	pressedAt time.Time
	lastAt    time.Time
	repeated  bool

	held action // With releases: the state of the keys in this frame.
}

// newControl returns controls for a screen that starts now.
func newControl(now time.Time) *control {
	c := &control{}
	c.reset(now)
	return c
}

// enter starts a new screen. Keys that are held now do nothing for half a
// second, except for directions and run. Jump, duck and climb end.
func (c *control) enter(now time.Time) {
	c.start, c.fresh = now, true
	c.duck, c.climb, c.jumpLeft, c.jumpGap, c.runPulse = false, false, 0, false, 0
	c.held = action{}
}

// reset is enter for a new life or level and after a pause: the walk ends too.
// The run of the fallback stays. A direction that is pressed after it, such as
// on the card of a level, is kept by enter, so that a player can run into a
// level.
func (c *control) reset(now time.Time) {
	c.enter(now)
	c.dir = 0
}

// runOn reports whether the fallback is running, for the status line.
func (c *control) runOn() bool { return c.running }

// isDown reports whether any key of a button is down.
func isDown(kb keyState, b button) bool {
	for _, k := range buttonKeys[b] {
		if kb.IsKeyDown(k) {
			return true
		}
	}
	return false
}

// frame reads the keys of a frame. key is the key press of the frame, or
// gp.KeyUnknown.
func (c *control) frame(now time.Time, kb keyState, key gp.KeyboardKey) {
	young := now.Sub(c.start) < ignoreAfter
	if kb.HasKeyReleases() {
		if !c.releases {
			// The first release or repeat: what was latched ends.
			c.releases = true
			c.dir, c.running, c.duck, c.climb, c.jumpLeft = 0, false, false, false, 0
		}
		c.readHeld(kb, young)
	} else {
		c.releases = false
		c.press(now, key, young)
	}
	c.fresh = false
}

// readHeld reads the state of the keys.
func (c *control) readHeld(kb keyState, young bool) {
	down := func(b button) bool {
		d := isDown(kb, b)
		if c.fresh {
			c.blocked[b] = d && (b == btnJump || b == btnDown || b == btnUp)
		}
		if !d || !young {
			c.blocked[b] = false
		}
		return d && !c.blocked[b]
	}
	in := action{jump: down(btnJump), run: down(btnRun), duck: down(btnDown), climb: down(btnUp)}
	// The newer of left and right wins.
	keys := make([]gp.KeyboardKey, 0, 6)
	keys = append(append(keys, buttonKeys[btnLeft]...), buttonKeys[btnRight]...)
	if k, ok := kb.LastKeyDown(keys...); ok {
		in.dir = 1
		if buttonOf(k) == btnLeft {
			in.dir = -1
		}
	}
	c.held = in
}

// isRepeat reports whether an event is the terminal repeating a held key, and
// notes it.
func (c *control) isRepeat(now time.Time, key gp.KeyboardKey) bool {
	if key == c.last && (now.Sub(c.lastAt) < repeatGap || !c.repeated && now.Sub(c.pressedAt) <= firstRepeat) {
		c.lastAt, c.repeated = now, true
		return true
	}
	c.last, c.pressedAt, c.lastAt, c.repeated = key, now, now, false
	return false
}

// press handles a key press of the fallback.
func (c *control) press(now time.Time, key gp.KeyboardKey, young bool) {
	b := buttonOf(key)
	if b == btnNone || c.isRepeat(now, lower(key)) {
		return
	}
	// A key that was held on the last screen does nothing at first.
	if young && b != btnLeft && b != btnRight && b != btnRun {
		return
	}
	ducked := c.duck
	c.duck = false
	switch b {
	case btnLeft:
		c.dir, c.climb = -1, false
	case btnRight:
		c.dir, c.climb = 1, false
	case btnDown:
		c.climb = false
		if c.dir != 0 {
			c.dir = 0
		} else if !ducked {
			c.duck = true
		}
	case btnUp:
		c.climb = true
	case btnJump, btnShort:
		c.climb = false
		c.jumpGap = c.jumpLeft > 0
		c.jumpLeft = heldJump
		if b == btnShort {
			c.jumpLeft = shortJump
		}
	case btnRun:
		c.running = !c.running
		// Run goes off and on, so that the world sees a press and throws a spark.
		c.runPulse = runPulseSize
	}
}

// tick returns the action of the next tick.
func (c *control) tick() action {
	if c.releases {
		return c.held
	}
	in := action{dir: c.dir, run: c.running, duck: c.duck, climb: c.climb}
	switch c.runPulse {
	case 2:
		in.run = false
	case 1:
		in.run = true
	}
	if c.runPulse > 0 {
		c.runPulse--
	}
	if c.jumpGap {
		c.jumpGap = false
	} else if c.jumpLeft > 0 {
		in.jump = true
		c.jumpLeft--
	}
	return in
}
