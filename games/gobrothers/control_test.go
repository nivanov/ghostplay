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
	"slices"
	"testing"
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

// fakeKeys is the state of the keys of a terminal.
type fakeKeys struct {
	releases bool
	down     []gp.KeyboardKey // In the order in which they were pressed.
}

func (k *fakeKeys) HasKeyReleases() bool            { return k.releases }
func (k *fakeKeys) IsKeyDown(x gp.KeyboardKey) bool { return slices.Contains(k.down, x) }
func (k *fakeKeys) LastKeyDown(keys ...gp.KeyboardKey) (gp.KeyboardKey, bool) {
	for i := len(k.down) - 1; i >= 0; i-- {
		if slices.Contains(keys, k.down[i]) {
			return k.down[i], true
		}
	}
	return gp.KeyUnknown, false
}

// keyDriver plays frames for a control, with its own clock.
type keyDriver struct {
	c    *control
	kb   *fakeKeys
	now  time.Time
	acts []action
}

// newDriver returns a driver that is past the half second of a new screen.
func newDriver(releases bool) *keyDriver {
	now := time.Unix(1000, 0)
	d := &keyDriver{c: newControl(now), kb: &fakeKeys{releases: releases}, now: now}
	d.frames(gp.FPS)
	d.acts = nil
	return d
}

// frame plays one frame of 2 ticks with a key press, or gp.KeyUnknown.
func (d *keyDriver) frame(key gp.KeyboardKey) action {
	d.now = d.now.Add(gp.FrameTime)
	d.c.frame(d.now, d.kb, key)
	var in action
	for range ticksPerFrame {
		in = d.c.tick()
		d.acts = append(d.acts, in)
	}
	return in
}

func (d *keyDriver) frames(n int) action {
	var in action
	for range n {
		in = d.frame(gp.KeyUnknown)
	}
	return in
}

// after waits and then presses a key.
func (d *keyDriver) after(wait time.Duration, key gp.KeyboardKey) action {
	d.now = d.now.Add(wait - gp.FrameTime)
	return d.frame(key)
}

// presses counts the ticks in which jump goes down.
func presses(acts []action) (n int) {
	prev := false
	for _, a := range acts {
		if a.jump && !prev {
			n++
		}
		prev = a.jump
	}
	return n
}

func TestFallbackDirections(t *testing.T) {
	d := newDriver(false)
	d.frame(gp.KeyRight)
	if in := d.frames(100); in.dir != 1 {
		t.Errorf("a walk doesn't go on: %+v", in)
	}
	if in := d.frame(gp.KeyLeft); in.dir != -1 {
		t.Errorf("the other direction doesn't turn: %+v", in)
	}
	if in := d.after(time.Second, gp.KeyDown); in.dir != 0 || in.duck {
		t.Errorf("Down while walking stops only: %+v", in)
	}
	if in := d.after(time.Second, gp.KeyDown); !in.duck {
		t.Errorf("Down while standing ducks: %+v", in)
	}
	if in := d.frames(60); !in.duck {
		t.Errorf("the duck ends without a key: %+v", in)
	}
	if in := d.after(time.Second, gp.KeyRight); in.duck || in.dir != 1 {
		t.Errorf("the next key ends the duck: %+v", in)
	}
	d.after(time.Second, gp.KeyUp)
	if in := d.frames(20); !in.climb {
		t.Errorf("Up doesn't climb: %+v", in)
	}
	if in := d.after(time.Second, gp.KeyLeft); in.climb {
		t.Errorf("climbing goes on after a direction: %+v", in)
	}
}

func TestFallbackJumps(t *testing.T) {
	for _, tc := range []struct {
		key   gp.KeyboardKey
		ticks int
	}{{gp.KeySpace, heldJump}, {gp.KeyLoZ, heldJump}, {gp.KeyUpK, heldJump}, {gp.KeyLoC, shortJump}} {
		d := newDriver(false)
		d.frame(tc.key)
		d.frames(100)
		got := 0
		for _, a := range d.acts {
			if a.jump {
				got++
			}
		}
		if got != tc.ticks || presses(d.acts) != 1 {
			t.Errorf("key %s: %d ticks and %d presses, want %d and 1", tc.key.ID(), got, presses(d.acts), tc.ticks)
		}
	}
	// A second press during a held jump is a new press.
	d := newDriver(false)
	d.frame(gp.KeySpace)
	d.frames(20)
	d.frame(gp.KeySpace)
	d.frames(20)
	if n := presses(d.acts); n != 2 {
		t.Errorf("%d presses, want 2", n)
	}
}

func TestFallbackRun(t *testing.T) {
	d := newDriver(false)
	d.frame(gp.KeyRight)
	d.frame(gp.KeyLoX)
	if in := d.frames(30); !in.run || in.dir != 1 || !d.c.runOn() {
		t.Errorf("X doesn't switch to running: %+v", in)
	}
	// Run and jump together.
	if in := d.frame(gp.KeySpace); !in.run || !in.jump || in.dir != 1 {
		t.Errorf("run and jump don't work together: %+v", in)
	}
	d.acts = nil
	d.after(time.Second, gp.KeyLoX)
	d.frames(10)
	if d.c.runOn() || d.acts[len(d.acts)-1].run {
		t.Error("X doesn't switch back to walking")
	}
	// The world sees a press of run also when X switches to walking: it throws a spark.
	rise := false
	for i := 1; i < len(d.acts); i++ {
		rise = rise || d.acts[i].run && !d.acts[i-1].run
	}
	if !rise {
		t.Error("no press of run when switching to walking")
	}
}

func TestRepeats(t *testing.T) {
	for _, gap := range []time.Duration{33 * time.Millisecond, 90 * time.Millisecond} {
		d := newDriver(false)
		d.frame(gp.KeyRight)
		d.after(time.Second, gp.KeyDown) // Stops.
		// The key is held: the first repeat after 500 ms, then fast ones.
		d.after(500*time.Millisecond, gp.KeyDown)
		for range 20 {
			if in := d.after(gap, gp.KeyDown); in.duck {
				t.Fatalf("%v: a repeat ducks", gap)
			}
		}
		// A new press after a break is not a repeat.
		if in := d.after(time.Second, gp.KeyDown); !in.duck {
			t.Errorf("%v: a new press is ignored", gap)
		}

		d = newDriver(false)
		d.frame(gp.KeySpace)
		d.after(550*time.Millisecond, gp.KeySpace)
		for range 40 {
			d.after(gap, gp.KeySpace)
		}
		d.frames(100)
		if n := presses(d.acts); n != 1 {
			t.Errorf("%v: a held jump key gives %d presses", gap, n)
		}

		d = newDriver(false)
		d.frame(gp.KeyLoX)
		d.after(500*time.Millisecond, gp.KeyLoX)
		for range 10 {
			d.after(gap, gp.KeyUpX)
		}
		if !d.c.runOn() {
			t.Errorf("%v: repeats switch the run off", gap)
		}
	}
}

func TestHeldKeys(t *testing.T) {
	d := newDriver(true)
	d.kb.down = []gp.KeyboardKey{gp.KeyLeft}
	if in := d.frame(gp.KeyLeft); in.dir != -1 {
		t.Errorf("left: %+v", in)
	}
	d.kb.down = append(d.kb.down, gp.KeyRight)
	if in := d.frame(gp.KeyUnknown); in.dir != 1 {
		t.Errorf("both directions: the newer one wins, got %+v", in)
	}
	d.kb.down = []gp.KeyboardKey{gp.KeyLeft}
	if in := d.frame(gp.KeyUnknown); in.dir != -1 {
		t.Errorf("after the release the older one is back: %+v", in)
	}
	d.kb.down = []gp.KeyboardKey{gp.KeyLoD, gp.KeyLoX, gp.KeySpace}
	if in := d.frame(gp.KeyUnknown); in != (action{dir: 1, run: true, jump: true}) {
		t.Errorf("run and jump together: %+v", in)
	}
	d.kb.down = []gp.KeyboardKey{gp.KeyLoS, gp.KeyLoW}
	if in := d.frame(gp.KeyUnknown); in != (action{duck: true, climb: true}) {
		t.Errorf("duck and climb: %+v", in)
	}
	d.kb.down = nil
	if in := d.frame(gp.KeyUnknown); in != (action{}) {
		t.Errorf("nothing is down: %+v", in)
	}
}

func TestShortTapAndOneJumpForEachPress(t *testing.T) {
	d := newDriver(true)
	d.kb.down = []gp.KeyboardKey{gp.KeySpace}
	d.frame(gp.KeySpace) // The engine keeps a key that is released at once down for one frame.
	d.kb.down = nil
	d.frames(5)
	ticks := 0
	for _, a := range d.acts {
		if a.jump {
			ticks++
		}
	}
	if ticks != ticksPerFrame {
		t.Errorf("a tap is %d ticks, want %d", ticks, ticksPerFrame)
	}

	// In the world, a held key gives one jump for each press.
	w := testWorld(t, formSmall, flat...)
	d = newDriver(true)
	jumps := 0
	play := func(frames int) {
		for range frames {
			d.now = d.now.Add(gp.FrameTime)
			d.c.frame(d.now, d.kb, gp.KeyUnknown)
			for range ticksPerFrame {
				jumps += count(w.tick(d.c.tick()), evJumpSmall)
			}
		}
	}
	d.kb.down = []gp.KeyboardKey{gp.KeySpace}
	play(100)
	if jumps != 1 {
		t.Errorf("%d jumps for one press", jumps)
	}
	d.kb.down = nil
	play(2)
	d.kb.down = []gp.KeyboardKey{gp.KeySpace}
	play(100)
	if jumps != 2 {
		t.Errorf("%d jumps for two presses", jumps)
	}
}

func TestChangeToHeldKeys(t *testing.T) {
	d := newDriver(false)
	d.frame(gp.KeyRight)
	d.frame(gp.KeyLoX)
	d.frame(gp.KeySpace)
	d.kb.releases = true // The first repeat or release.
	if in := d.frame(gp.KeyUnknown); in != (action{}) {
		t.Errorf("latched keys go on: %+v", in)
	}
	if d.c.runOn() {
		t.Error("the run is still latched")
	}

	d = newDriver(false)
	d.frame(gp.KeyRight)
	d.kb.releases, d.kb.down = true, []gp.KeyboardKey{gp.KeyRight, gp.KeyLoX}
	if in := d.frame(gp.KeyRight); in.dir != 1 || !in.run {
		t.Errorf("keys that are down go on: %+v", in)
	}
}

func TestKeysFromTheLastScreen(t *testing.T) {
	// With key releases: a held jump does nothing for half a second, directions
	// and run work at once.
	d := newDriver(true)
	d.kb.down = []gp.KeyboardKey{gp.KeySpace, gp.KeyRight, gp.KeyLoX}
	d.c.reset(d.now)
	for i := range 10 {
		if in := d.frame(gp.KeyUnknown); in.jump || in.dir != 1 || !in.run {
			t.Fatalf("frame %d: %+v", i, in)
		}
	}
	if in := d.frames(10); !in.jump {
		t.Error("the key doesn't act after half a second")
	}
	// A key that is pressed after the screen started acts at once.
	d.kb.down = nil
	d.c.reset(d.now)
	d.frame(gp.KeyUnknown)
	d.kb.down = []gp.KeyboardKey{gp.KeySpace}
	if in := d.frame(gp.KeySpace); !in.jump {
		t.Error("a new press is ignored")
	}

	// Without them: the repeats of a held key never act.
	d = newDriver(false)
	d.frame(gp.KeySpace)
	d.c.reset(d.now)
	d.acts = nil
	for range 30 {
		d.after(40*time.Millisecond, gp.KeySpace)
	}
	if presses(d.acts) != 0 {
		t.Error("a held key jumps")
	}
	d.c.reset(d.now)
	if in := d.after(40*time.Millisecond, gp.KeyRight); in.dir != 1 {
		t.Error("a direction is ignored at the start")
	}
}
