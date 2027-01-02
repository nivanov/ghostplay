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
	"math"
	"strings"
	"testing"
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

func near(t *testing.T, what string, got, want, tolerance float64) {
	t.Helper()
	if math.Abs(got-want) > tolerance {
		t.Errorf("%s is %.3f, want %.2f", what, got, want)
	}
}

// speedUp brings the player to a speed on flat ground.
func speedUp(t *testing.T, w *world, speed int) {
	t.Helper()
	switch speed {
	case walkSpeed:
		until(t, w, right, 100, func() bool { return w.p.vx == speed })
	case runSpeed:
		until(t, w, run, 100, func() bool { return w.p.vx == speed })
	}
}

// jumpFrom jumps at a speed, holding the key for hold ticks (0: all the time).
func jumpFrom(t *testing.T, speed, hold int) (height, length float64, ticks int) {
	t.Helper()
	w := testWorld(t, formSmall, flat...)
	speedUp(t, w, speed)
	in := jump
	if speed > 0 {
		in.dir, in.run = 1, speed == runSpeed
	}
	x, floor, top := w.p.x, w.p.y, w.p.y
	for ticks = 1; ticks < 200; ticks++ {
		if hold > 0 && ticks > hold {
			in.jump = false
		}
		w.tick(in)
		top = min(top, w.p.y)
		if w.p.onGround {
			break
		}
	}
	return tiles(floor - top), tiles(w.p.x - x), ticks
}

func TestJumpTable(t *testing.T) {
	for _, c := range []struct {
		name          string
		speed         int
		height, short float64
		length        float64
		ticks         int
	}{
		{"standing", 0, 4.12, 1.45, 0, 53},
		{"walking", walkSpeed, 4.39, 1.63, 5.7, 58},
		{"running", runSpeed, 5.16, 1.77, 9.1, 57},
	} {
		t.Run(c.name, func(t *testing.T) {
			height, length, ticks := jumpFrom(t, c.speed, 0)
			near(t, "height", height, c.height, 0.01)
			near(t, "length", length, c.length, 0.05)
			if ticks != c.ticks {
				t.Errorf("a held jump takes %d ticks, want %d", ticks, c.ticks)
			}
			short, _, _ := jumpFrom(t, c.speed, 1)
			near(t, "height of a 1 tick jump", short, c.short, 0.01)
		})
	}
}

func TestSpeedingUpAndStopping(t *testing.T) {
	w := testWorld(t, formSmall, flat...)
	x := w.p.x
	n := until(t, w, run, 100, func() bool { return w.p.vx == runSpeed })
	if n != 61 {
		t.Errorf("full speed after %d ticks, want 61", n)
	}
	near(t, "way to full speed", tiles(w.p.x-x), 4.6, 0.05)
	x = w.p.x
	until(t, w, idle, 100, func() bool { return w.p.vx == 0 })
	near(t, "way to a stop", tiles(w.p.x-x), 4.0, 0.05)

	speedUp(t, w, runSpeed)
	x = w.p.x
	var events []event
	for range 100 {
		events = append(events, w.tick(left)...)
		if w.p.dir == -1 {
			break
		}
	}
	near(t, "way of a skid", tiles(w.p.x-x), 1.9, 0.05)
	if w.p.vx != 0 || count(events, evSkid) != 1 {
		t.Errorf("after the skid vx is %d with %d skid events", w.p.vx, count(events, evSkid))
	}
}

func TestRunSpeedStaysAfterTheRunKey(t *testing.T) {
	w := testWorld(t, formSmall, flat...)
	speedUp(t, w, runSpeed)
	steps(w, right, runKeepTicks)
	if w.p.vx != runSpeed {
		t.Fatalf("speed is %d 10 ticks after the run key", w.p.vx)
	}
	w.tick(right)
	if w.p.vx != runSpeed-friction {
		t.Errorf("speed is %d in the 11th tick", w.p.vx)
	}
}

func TestSteeringInTheAir(t *testing.T) {
	w := testWorld(t, formSmall, flat...)
	speedUp(t, w, walkSpeed)
	steps(w, action{dir: 1, jump: true}, 5)
	steps(w, action{jump: true}, 5)
	if w.p.vx != walkSpeed {
		t.Errorf("without a key the speed in the air is %d", w.p.vx)
	}
	steps(w, action{dir: 1, run: true, jump: true}, 20)
	if w.p.vx != walkSpeed {
		t.Errorf("a walking jump reaches speed %d", w.p.vx)
	}
	steps(w, action{dir: -1, jump: true}, 5)
	if w.p.vx != walkSpeed-5*runAccel/1 && w.p.vx >= walkSpeed {
		t.Errorf("steering back does nothing: %d", w.p.vx)
	}
	if w.p.dir != 1 {
		t.Error("the player turned in the air")
	}
}

func TestJumpEarly(t *testing.T) {
	// The landing of a standing jump with a short press.
	air := testWorld(t, formSmall, flat...)
	air.tick(jump)
	total := 1 + until(t, air, idle, 100, func() bool { return air.p.onGround })
	for before, want := range map[int]bool{1: true, jumpEarly: true, jumpEarly + 1: false} {
		w := testWorld(t, formSmall, flat...)
		w.tick(jump)
		// The press is in the given tick before the first tick on the ground.
		steps(w, idle, total-1-before)
		steps(w, jump, before)
		if !w.p.onGround {
			t.Fatalf("%d: not on the ground after the jump", before)
		}
		if got := count(w.tick(jump), evJumpSmall) == 1; got != want {
			t.Errorf("press %d ticks before the landing: jump is %v", before, got)
		}
	}
}

func TestJumpLate(t *testing.T) {
	for _, c := range []struct {
		after int
		want  bool
	}{{1, true}, {jumpLate, true}, {jumpLate + 1, false}} {
		w := testWorld(t, formSmall, "  @", "####")
		until(t, w, right, 100, func() bool { return !w.p.onGround })
		steps(w, right, c.after-1)
		if got := count(w.tick(action{dir: 1, jump: true}), evJumpSmall) == 1; got != c.want {
			t.Errorf("jump in tick %d after the edge is %v", c.after, got)
		}
	}
}

func TestOneJumpForEachPress(t *testing.T) {
	w := testWorld(t, formSmall, flat...)
	if n := count(steps(w, jump, 200), evJumpSmall); n != 1 {
		t.Errorf("a held key jumps %d times", n)
	}
}

func TestHeadAtACorner(t *testing.T) {
	// A stone 4 rows above the feet, in column 5.
	rows := []string{"     X", "", "", "", "  @", strings.Repeat("#", 30)}
	for _, c := range []struct {
		overlap int // Units of the player below the stone.
		aside   bool
	}{{1, true}, {4, true}, {5, false}, {9, false}} {
		w := testWorld(t, formSmall, rows...)
		w.p.x = 5*tileSize - w.p.w + c.overlap*unit
		events := steps(w, jump, 20)
		aside := w.p.x == 5*tileSize-w.p.w
		if aside != c.aside || (count(events, evThud) == 0) != c.aside {
			t.Errorf("overlap of %d units: moved aside %v, %d thuds", c.overlap, aside, count(events, evThud))
		}
		if c.aside && w.p.y-w.p.h >= 8*tileSize {
			t.Errorf("overlap of %d units: the player does not rise on", c.overlap)
		}
	}
}

func TestTheNearerBlockIsHit(t *testing.T) {
	w := testWorld(t, formSmall, "     ??", "", "", "", "  @", strings.Repeat("#", 30))
	w.p.x = 6*tileSize - w.p.w/2 - unit // More under column 5.
	steps(w, jump, 20)
	a := w.here()
	if a.tileAt(5, 7) != tilePlain || a.tileAt(6, 7) != tileDrumChime {
		t.Errorf("tiles are %d and %d", a.tileAt(5, 7), a.tileAt(6, 7))
	}
}

func TestSlidingWhileDucking(t *testing.T) {
	w := testWorld(t, formBig, flat...)
	speedUp(t, w, runSpeed)
	x := w.p.x
	until(t, w, action{dir: 1, run: true, duck: true}, 100, func() bool { return w.p.vx == 0 })
	if !w.p.ducking || w.p.h != duckHeight {
		t.Error("not ducking")
	}
	near(t, "slide", tiles(w.p.x-x), 4.0, 0.05)
	if count(w.tick(action{duck: true, jump: true}), evJumpBig) != 1 || !w.p.ducking {
		t.Error("can't jump while ducking")
	}
}

func TestSmallCantDuck(t *testing.T) {
	w := testWorld(t, formSmall, flat...)
	w.tick(duck)
	if w.p.ducking {
		t.Error("a small player ducks")
	}
}

func TestPushedOnBelowALowCeiling(t *testing.T) {
	// A ceiling 1 tile above the floor in columns 4 to 6.
	w := testWorld(t, formBig, "    XXX", "  @", strings.Repeat("#", 30))
	place(w, 2)
	until(t, w, action{dir: 1, duck: true}, 1, func() bool { return w.p.ducking })
	w.p.x, w.p.vx = 5*tileSize, 0
	x := w.p.x
	w.tick(idle)
	if !w.p.ducking || w.p.x != x+duckPush {
		t.Fatalf("pushed %d subs, ducking %v", w.p.x-x, w.p.ducking)
	}
	until(t, w, idle, 100, func() bool { return !w.p.ducking })
	if w.p.x < 7*tileSize || w.here().solidIn(w.p.x, w.p.y, w.p.w, w.p.h) {
		t.Errorf("stands at %d units", w.p.x/unit)
	}
}

func TestGapOfOneTile(t *testing.T) {
	rows := []string{"  @", strings.Repeat("#", 12) + " " + strings.Repeat("#", 20)}
	for col := range 8 { // Several phases of the steps.
		w := testWorld(t, formSmall, rows...)
		w.p.x = col * unit
		for w.p.x < 16*tileSize && w.status == statusPlay {
			w.tick(run)
			if w.p.vx == runSpeed && w.p.x > 14*tileSize {
				break
			}
		}
		if w.status != statusPlay || w.p.y != 12*tileSize {
			t.Errorf("start %d: a run does not cross the gap", col)
		}
	}
	w := testWorld(t, formSmall, rows...)
	place(w, 9)
	until(t, w, right, 200, func() bool { return w.status == statusDead })
}

func TestRunOntoAOneTileGapAtAllPhases(t *testing.T) {
	rows := []string{"  @", strings.Repeat("#", 20) + " " + strings.Repeat("#", 20)}
	for offset := range 16 {
		w := testWorld(t, formSmall, rows...)
		speedUp(t, w, runSpeed)
		w.p.x = 17*tileSize + offset*unit
		steps(w, run, 30)
		if w.status != statusPlay || w.p.x < 21*tileSize {
			t.Errorf("offset %d: fell into the gap", offset)
		}
	}
}

func TestIce(t *testing.T) {
	w := testWorld(t, formSmall, "  @", strings.Repeat("I", 100))
	w.tick(right)
	if w.p.vx != walkAccel/2 {
		t.Errorf("speeds up by %d on ice", w.p.vx)
	}
	speedUp(t, w, walkSpeed)
	w.tick(idle)
	if w.p.vx != walkSpeed-friction/2 {
		t.Errorf("slows down by %d on ice", walkSpeed-w.p.vx)
	}
}

func TestNoTunneling(t *testing.T) {
	if top := max(jumpClasses[2].speed, shellSpeed, sparkSpeed, maxFall, kettleSpeed, deathJump); top >= maxScrollBudget {
		t.Fatalf("speed %d can jump over a tile", top)
	}
	// A floor and a wall that are 1 tile thin.
	w := testWorld(t, formSmall, "  @", "##########", "", "")
	w.p.y, w.p.onGround = 2*tileSize, false
	w.p.vy = maxFall
	until(t, w, idle, 100, func() bool { return w.p.onGround })
	if w.p.y != 10*tileSize {
		t.Errorf("landed at %d units", w.p.y/unit)
	}
	w = testWorld(t, formSmall, "  @   X", "##########")
	w.p.vx = 3 * runSpeed
	steps(w, run, 60)
	if w.p.x+w.p.w != 6*tileSize {
		t.Errorf("right edge at %d units, want 96", (w.p.x+w.p.w)/unit)
	}
}

func TestFallSpeedIsReset(t *testing.T) {
	w := testWorld(t, formSmall, flat...)
	w.p.y, w.p.onGround = -20*tileSize, false
	var speeds []int
	for range 14 {
		w.tick(idle)
		speeds = append(speeds, w.p.vy)
	}
	want := []int{17920, 16384, 18176, 16384}
	for i, v := range want {
		if speeds[9+i] != v {
			t.Fatalf("speeds of the fall are %v", speeds)
		}
	}
}

// A ducking player who faces a wall below a low ceiling is not stuck: they are
// pushed out to the other side.
func TestPushedOutOfADeadEnd(t *testing.T) {
	w := testWorld(t, formBig, "    XXXX", "  @    X", strings.Repeat("#", 30))
	place(w, 2)
	until(t, w, action{dir: 1, duck: true}, 1, func() bool { return w.p.ducking })
	w.p.x, w.p.vx = 7*tileSize-w.p.w, 0
	until(t, w, idle, 200, func() bool { return !w.p.ducking })
	if w.p.x >= 4*tileSize || w.here().solidIn(w.p.x, w.p.y, w.p.w, w.p.h) {
		t.Errorf("stands at %d units", w.p.x/unit)
	}
}
