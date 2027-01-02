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

// ctlRig feeds a control with frames at times in ms after the end of the first quiet time.
type ctlRig struct {
	c     *control
	start time.Time
}

func newCtlRig() ctlRig {
	now := time.Unix(1000, 0)
	return ctlRig{newControl(now), now.Add(ctlQuiet)}
}

func (r ctlRig) at(ms int) time.Time { return r.start.Add(time.Duration(ms) * time.Millisecond) }

// press is a frame without key releases.
func (r ctlRig) press(ms int, key gp.KeyboardKey) action {
	r.c.frame(r.at(ms), keyInput{key: key, pressed: key != gp.KeyUnknown})
	return r.c.action()
}

// down is a frame with key releases. The keys are in the order in which they were pressed.
func (r ctlRig) down(ms int, keys ...gp.KeyboardKey) action {
	r.c.frame(r.at(ms), keyInput{
		releases: true,
		isDown:   func(k gp.KeyboardKey) bool { return slices.Contains(keys, k) },
		lastDown: func(of ...gp.KeyboardKey) (gp.KeyboardKey, bool) {
			for _, k := range slices.Backward(keys) {
				if slices.Contains(of, k) {
					return k, true
				}
			}
			return gp.KeyUnknown, false
		},
	})
	return r.c.action()
}

func ctlCheck(t *testing.T, name string, got, want action) {
	t.Helper()
	if got != want {
		t.Errorf("%s: %+v, want %+v", name, got, want)
	}
}

func TestKeysHeld(t *testing.T) {
	r := newCtlRig()
	ctlCheck(t, "left and fire", r.down(0, gp.KeyLeft, gp.KeySpace), action{dir: -1, fire: true})
	ctlCheck(t, "both, right is newer", r.down(33, gp.KeyLoA, gp.KeyLoD), action{dir: 1})
	ctlCheck(t, "right released", r.down(66, gp.KeyLoA), action{dir: -1})
	ctlCheck(t, "released", r.down(99), action{})
	if !r.c.held() {
		t.Error("held is false")
	}
}

func TestKeysHeldBolt(t *testing.T) {
	r := newCtlRig()
	for _, key := range ctlBoltKeys {
		ctlCheck(t, "press", r.down(0, key), action{bolt: true})
		ctlCheck(t, "still down", r.down(33, key), action{})
		ctlCheck(t, "released", r.down(66), action{})
	}
	// A frame without a tick keeps the bolt for the next tick, which is the only one with it.
	r.down(99)
	r.c.frame(r.at(132), keyInput{releases: true,
		isDown:   func(k gp.KeyboardKey) bool { return k == gp.KeyLoX },
		lastDown: func(...gp.KeyboardKey) (gp.KeyboardKey, bool) { return gp.KeyUnknown, false }})
	ctlCheck(t, "next frame", r.down(165, gp.KeyLoX), action{bolt: true})
	ctlCheck(t, "next tick", r.c.action(), action{})
}

func TestKeysFallbackMoves(t *testing.T) {
	r := newCtlRig()
	for i, tt := range []struct {
		key gp.KeyboardKey
		dir int
	}{
		{gp.KeyLeft, -1}, {gp.KeyUnknown, -1}, {gp.KeyRight, 1}, {gp.KeyDown, 0},
		{gp.KeyUpA, -1}, {gp.KeyLoS, 0}, {gp.KeyUpD, 1}, {gp.KeyUpS, 0},
		{gp.KeyLoD, 1}, {gp.KeyLoA, -1}, {gp.KeyEnter, -1},
	} {
		ctlCheck(t, tt.key.ID(), r.press(i*33, tt.key), action{dir: tt.dir})
	}
	if r.c.held() {
		t.Error("held is true")
	}
}

func TestKeysFallbackRepeats(t *testing.T) {
	for _, gap := range []int{33, 90} {
		r := newCtlRig()
		ctlCheck(t, "space", r.press(0, gp.KeySpace), action{fire: true})
		ms := 500 // The first repeat.
		for range 20 {
			ctlCheck(t, "space held", r.press(ms, gp.KeySpace), action{fire: true})
			ms += gap
		}
		ctlCheck(t, "space again", r.press(ms+500, gp.KeySpace), action{})
		for _, key := range []gp.KeyboardKey{gp.KeyLoX, gp.KeyUpX, gp.KeyUp, gp.KeyLoW, gp.KeyUpW} {
			ms += 1000
			r.c.resetKeys(r.at(ms - 600))
			bolts := 0
			if r.press(ms, key).bolt {
				bolts++
			}
			for i := range 20 {
				if r.press(ms+500+i*gap, key).bolt {
					bolts++
				}
			}
			ms += 500 + 20*gap
			if bolts != 1 {
				t.Errorf("%s at %d ms: %d bolts", key.ID(), gap, bolts)
			}
		}
	}
}

func TestKeysFallbackPresses(t *testing.T) {
	r := newCtlRig()
	ctlCheck(t, "on", r.press(0, gp.KeySpace), action{fire: true})
	ctlCheck(t, "another key", r.press(40, gp.KeyLeft), action{dir: -1, fire: true})
	ctlCheck(t, "off at once after it", r.press(80, gp.KeySpace), action{dir: -1})
	ctlCheck(t, "on after the repeat time", r.press(700, gp.KeySpace), action{dir: -1, fire: true})
	ctlCheck(t, "bolt", r.press(1000, gp.KeyLoX), action{dir: -1, fire: true, bolt: true})
	ctlCheck(t, "second press", r.press(1700, gp.KeyLoX), action{dir: -1, fire: true, bolt: true})
}

func TestKeysChange(t *testing.T) {
	r := newCtlRig()
	r.press(0, gp.KeyLeft)
	r.press(33, gp.KeySpace)
	ctlCheck(t, "nothing is down", r.down(66), action{})

	r = newCtlRig()
	r.press(0, gp.KeyLeft)
	r.press(33, gp.KeySpace)
	ctlCheck(t, "keys are down", r.down(66, gp.KeyLeft, gp.KeySpace), action{dir: -1, fire: true})

	// The repeat that shows the releases must not start the bolt again.
	r = newCtlRig()
	ctlCheck(t, "bolt", r.press(0, gp.KeyUpX), action{bolt: true})
	ctlCheck(t, "same press", r.down(500, gp.KeyLoX), action{})
	r.down(533)
	ctlCheck(t, "new press", r.down(566, gp.KeyLoX), action{bolt: true})

	// A bolt key that goes down in the frame of the change does.
	r = newCtlRig()
	r.press(0, gp.KeySpace)
	ctlCheck(t, "new key", r.down(500, gp.KeySpace, gp.KeyLoX), action{fire: true, bolt: true})
}

func TestKeysFromTheLastScreen(t *testing.T) {
	r := newCtlRig()
	r.c.resetKeys(r.at(0))
	ctlCheck(t, "held", r.down(100, gp.KeyLeft, gp.KeySpace, gp.KeyLoX), action{})
	ctlCheck(t, "after half a second", r.down(500, gp.KeyLeft, gp.KeySpace, gp.KeyLoX), action{dir: -1, fire: true})

	r = newCtlRig()
	r.c.resetKeys(r.at(0))
	for ms := 0; ms < 900; ms += 33 {
		ctlCheck(t, "repeats of Space", r.press(ms, gp.KeySpace), action{})
	}
	for ms := 1000; ms < 1900; ms += 33 {
		if r.press(ms, gp.KeyLoX).bolt != (ms == 1000) {
			t.Errorf("bolt at %d ms", ms)
		}
	}
}

// Without key releases, quick taps of Space keep firing. A tap after a pause stops.
func TestKeysTapping(t *testing.T) {
	r := newCtlRig()
	for ms := 0; ms <= 2000; ms += 200 {
		ctlCheck(t, "tap", r.press(ms, gp.KeySpace), action{fire: true})
	}
	ctlCheck(t, "tap after a pause", r.press(2700, gp.KeySpace), action{})
}
