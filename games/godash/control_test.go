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
	"fmt"
	"testing"
	"time"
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

// keyTest plays keys in a small world. The time is in milliseconds.
type keyTest struct {
	t    *testing.T
	w    *world
	c    control
	tick int // Length of a tick.
	now  int
	next int // Time of the next tick.
}

func newKeyTest(t *testing.T, tick int, rows ...string) *keyTest {
	return &keyTest{t: t, w: newTestWorld(t, rows...), tick: tick, next: tick / 2}
}

func at(ms int) time.Time { return time.Unix(1000, 0).Add(time.Duration(ms) * time.Millisecond) }

// wait plays until the time.
func (k *keyTest) wait(until int) {
	for ; k.now < until; k.now++ {
		if k.now == k.next {
			k.w.tick(k.c.next(at(k.now), k.w))
			k.next += k.tick
		}
	}
}

func (k *keyTest) press(dir direction) { k.c.press(action{dir: dir}, at(k.now)) }

// hold presses a key and holds it. The terminal repeats it after 400 ms.
func (k *keyTest) hold(dir direction, until, repeat int) {
	k.press(dir)
	for next := k.now + 400; next <= until; next += repeat {
		k.wait(next)
		k.press(dir)
	}
	k.wait(until)
}

// column returns the column of the player on the small map.
func (k *keyTest) column() int { return k.w.player%mapW - 1 }

const wideMap = "p                              "

func forTicks(t *testing.T, f func(t *testing.T, tick int)) {
	for _, tick := range []int{61, 120, 191} {
		t.Run(fmt.Sprint(tick), func(t *testing.T) { f(t, tick) })
	}
}

func TestTaps(t *testing.T) {
	forTicks(t, func(t *testing.T, tick int) {
		k := newKeyTest(t, tick, wideMap)
		k.press(dirRight)
		k.wait(1000)
		if k.column() != 1 {
			t.Errorf("a tap is %d steps, want 1", k.column())
		}
		k.press(dirRight)
		k.wait(1150)
		k.press(dirRight)
		k.wait(2000)
		if k.column() != 3 {
			t.Errorf("2 quick taps are %d steps, want 2", k.column()-1)
		}
	})
}

func TestStepsThatWait(t *testing.T) {
	k := newKeyTest(t, 1000, wideMap, " ")
	for range 4 {
		k.now += 150
		k.press(dirRight)
	}
	k.now, k.next = 0, 0
	k.wait(5000)
	if k.column() != maxSteps {
		t.Errorf("%d steps after 4 taps before a tick, want %d", k.column(), maxSteps)
	}

	k = newKeyTest(t, 1000, wideMap, " ")
	k.press(dirRight)
	k.press(dirRight)
	k.press(dirDown)
	k.wait(5000)
	if k.column() != 0 || k.w.player != testCell(0, 1) {
		t.Errorf("another direction doesn't replace the steps: the player is at %d", k.w.player)
	}
}

func TestHeldKey(t *testing.T) {
	forTicks(t, func(t *testing.T, tick int) {
		for _, repeat := range []int{33, 90} {
			k := newKeyTest(t, tick, wideMap)
			k.hold(dirRight, 2000, repeat)
			// The first step, then nothing until the repeats start, and then one step in each tick.
			want := 1 + (2000-400)/tick
			if n := k.column(); n < want-1 || n > want+1 {
				t.Errorf("repeat %d: %d steps in 2 seconds, want %d", repeat, n, want)
			}
			before := k.column()
			k.wait(4000)
			// It goes on for less than 120 ms.
			if n := k.column() - before; n > 1+int(holdEnd/time.Millisecond)/tick {
				t.Errorf("repeat %d: %d steps after the key was released", repeat, n)
			}
			k.press(dirLeft)
			before = k.column()
			k.wait(5000)
			if k.column() != before-1 {
				t.Errorf("repeat %d: a tap after that is %d steps", repeat, before-k.column())
			}
		}
	})
}

func TestShortHold(t *testing.T) {
	// The key is released right after the first repeats. Repeats that are faster than a finger aren't taps.
	k := newKeyTest(t, 191, wideMap)
	k.hold(dirRight, 440, 33)
	k.wait(3000)
	if k.column() > 3 {
		t.Errorf("%d steps, want 3 at most", k.column())
	}
}

func TestOtherKeyEndsHold(t *testing.T) {
	forTicks(t, func(t *testing.T, tick int) {
		k := newKeyTest(t, tick, wideMap, wideMap[1:]+" ")
		k.hold(dirRight, 1000, 33)
		k.press(dirDown)
		x := k.column()
		k.wait(2000)
		if k.column() != x || k.w.player/mapW != 2 {
			t.Errorf("the player is in cell %d,%d, want %d,2", k.w.player%mapW, k.w.player/mapW, x+1)
		}
	})
}

func TestStop(t *testing.T) {
	for _, isRun := range []bool{false, true} {
		k := newKeyTest(t, 100, wideMap)
		k.c.isRun = isRun
		k.hold(dirRight, 1000, 33)
		k.c.stop()
		x := k.column()
		k.wait(2000)
		if k.column() != x || k.c.isRun != isRun {
			t.Errorf("run mode %t: the player goes on after a stop", isRun)
		}
	}
}

func TestStepPushes(t *testing.T) {
	pushed := 0
	for seed := range uint32(100) {
		k := newKeyTest(t, 100, "pr   ")
		k.w.rand.seed(seed)
		k.press(dirRight)
		k.wait(3000)
		switch k.column() {
		case 0: // No luck in 8 ticks. The chance for this is 10%.
		case 1:
			pushed++
		default:
			t.Fatalf("a tap pushed the boulder by %d cells", k.column())
		}
	}
	if pushed < 80 || pushed > 97 {
		t.Errorf("%d of 100 taps pushed the boulder, want about 90", pushed)
	}
}

func TestPushEnds(t *testing.T) {
	k := newKeyTest(t, 100, "prW", " ")
	k.press(dirRight)
	k.wait(500)
	k.press(dirDown)
	k.wait(700)
	if k.w.player != testCell(0, 1) {
		t.Error("another key doesn't end a push")
	}

	k = newKeyTest(t, 100, "prW")
	k.press(dirRight)
	k.wait(2000)
	if len(k.c.steps) != 0 {
		t.Error("the step is still waiting after 8 ticks")
	}
}

func TestRunMode(t *testing.T) {
	forTicks(t, func(t *testing.T, tick int) {
		k := newKeyTest(t, tick, "p .d.W", "  ")
		k.c.toggle()
		k.press(dirRight)
		k.wait(20 * tick)
		if k.column() != 4 || k.c.run.dir != dirNone {
			t.Errorf("the run ends in column %d, want 4", k.column())
		}
		k.press(dirLeft)
		k.wait(22*tick + tick/2)
		k.press(dirDown) // The way is blocked there.
		k.wait(40 * tick)
		if x := k.column(); x == 0 || x == 4 {
			t.Errorf("another key doesn't end the run: column %d", x)
		}
		k.press(dirLeft)
		k.c.toggle()
		x := k.column()
		k.wait(60 * tick)
		if k.column() != x {
			t.Error("the change of the mode doesn't end the run")
		}
	})
}

func TestRunPushes(t *testing.T) {
	best := 0
	for seed := range uint32(20) {
		k := newKeyTest(t, 100, "pr        W")
		k.w.rand.seed(seed)
		k.c.toggle()
		k.press(dirRight)
		k.wait(20000)
		best = max(best, k.column())
		if k.c.run.dir != dirNone {
			t.Fatal("the run doesn't end at a boulder that is stuck")
		}
	}
	if best != 8 {
		t.Errorf("the best run gets to column %d, want 8", best)
	}
}

func TestSnaps(t *testing.T) {
	for _, isRun := range []bool{false, true} {
		k := newKeyTest(t, 100, "p...")
		k.c.isRun = isRun
		k.c.press(action{dirRight, true}, at(0))
		k.wait(500)
		wantMap(t, k.w, "p ..")

		k = newKeyTest(t, 100, "p...")
		k.c.isRun = isRun
		k.c.snap()
		k.press(dirRight)
		k.wait(500)
		wantMap(t, k.w, "p ..")
		k.press(dirRight) // Only one direction after the key is a snap.
		k.wait(1000)
		if k.column() == 0 {
			t.Error("the second direction is a snap too")
		}
	}
}

func TestKeysBeforeBirth(t *testing.T) {
	k := newKeyTest(t, 100, "P   ")
	k.press(dirRight)
	k.wait(3000)
	if k.column() != 1 {
		t.Errorf("the player is in column %d, want 1 after the birth", k.column())
	}
}
