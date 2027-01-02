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

// pool is a map of kind water with a floor in row 11.
func pool(t *testing.T, header string, f form, lower ...string) *world {
	t.Helper()
	p := newPlayerState()
	p.form = f
	return newWorld(testLevel(t, "kind: water\n"+header, lower...), 1, p, 1)
}

var seaFloor = []string{"  @", strings.Repeat("#", 100)}

// afloat puts the player at rest in the water, with the feet on a row.
func afloat(w *world, row int) {
	w.p.y, w.p.vy, w.p.onGround = row*tileSize, 0, false
}

// rise counts the ticks and the height of a stroke until the player stops.
func rise(w *world, held int) (ticks, height int) {
	start := w.p.y
	for i := 0; ; i++ {
		w.tick(action{jump: i < held})
		if w.p.vy >= 0 {
			return i + 1, start - w.p.y
		}
		ticks = i
	}
}

// The numbers are by hand. The first tick moves 6144 and adds the gravity.
//
// A tap: the key is down for 1 tick, so 6144, then speeds of 6144-208 = 5936,
// 160 less in each tick: 38 ticks from 5936 to 16, which are
// 38*5936 - 160*(37*38/2) = 113088. Together 119232 subs in 39 ticks.
//
// Held: speeds 6144, 208 less in each tick: 30 ticks from 6144 to 112, which
// are 30*6144 - 208*(29*30/2) = 93840 subs.
func TestStroke(t *testing.T) {
	for _, c := range []struct {
		name                string
		held, ticks, height int
	}{{"tap", 1, 39, 119232}, {"held", 100, 30, 93840}} {
		w := pool(t, "", formSmall, seaFloor...)
		afloat(w, 9)
		ticks, height := rise(w, c.held)
		if ticks != c.ticks || height != c.height {
			t.Errorf("%s: %d ticks and %d subs, want %d and %d", c.name, ticks, height, c.ticks, c.height)
		}
	}
}

func TestStrokeNeedsAPress(t *testing.T) {
	w := pool(t, "", formSmall, seaFloor...)
	events := steps(w, jump, 5)
	if count(events, evSwim) != 1 || count(events, evJumpSmall) != 0 {
		t.Fatalf("%d strokes, %d jumps from the ground", count(events, evSwim), count(events, evJumpSmall))
	}
	// A second press sets the speed again, it does not add.
	w.tick(idle)
	w.tick(jump)
	if w.p.vy != -strokeSpeed+swimGravityHeld {
		t.Fatalf("speed %d after a second stroke", w.p.vy)
	}
}

func TestSinking(t *testing.T) {
	w := pool(t, "", formSmall, "  @")
	afloat(w, 2)
	steps(w, idle, 51)
	if w.p.vy != 51*swimGravity {
		t.Fatalf("speed %d after 51 ticks", w.p.vy)
	}
	steps(w, idle, 1)
	if w.p.vy != sinkSpeed {
		t.Fatalf("sinks at %d, not %d", w.p.vy, sinkSpeed)
	}
}

func TestSwimToTheSide(t *testing.T) {
	w := pool(t, "", formSmall, seaFloor...)
	// On the ground: 152 more in each tick up to 4352, also with run.
	steps(w, run, 28)
	if w.p.vx != 28*walkAccel {
		t.Fatalf("speed %d", w.p.vx)
	}
	steps(w, run, 100)
	if w.p.vx != swimSpeed || !w.p.onGround {
		t.Fatalf("walks at %d on the ground", w.p.vx)
	}
	w.tick(action{dir: 1, jump: true})
	steps(w, run, 30)
	if w.p.vx != swimSpeed {
		t.Fatalf("swims at %d", w.p.vx)
	}
	steps(w, idle, 5)
	if w.p.vx != swimSpeed {
		t.Fatalf("the speed does not stay without a key: %d", w.p.vx)
	}
}

func TestSurface(t *testing.T) {
	w := pool(t, "", formBig, seaFloor...)
	for i := range 600 {
		w.tick(action{jump: i%2 == 0})
		if w.p.y-w.p.h < surfaceRow*tileSize {
			t.Fatalf("tick %d: head above row 1 at %d", i, w.p.y-w.p.h)
		}
	}
	if w.p.y-w.p.h > 2*tileSize {
		t.Fatalf("did not swim up: %v", tiles(w.p.y-w.p.h))
	}
}

func TestNoStompInWater(t *testing.T) {
	w := pool(t, "", formSmall, "  @", "  c", strings.Repeat("#", 100))
	w.p.y, w.p.onGround, w.p.vy = w.here().enemies[0].y-w.here().enemies[0].h-unit, false, 4096
	w.p.x = w.here().enemies[0].x
	events := steps(w, idle, 20)
	if count(events, evStomp) != 0 || count(events, evLostLife) != 1 {
		t.Fatalf("stomps %d, lives lost %d", count(events, evStomp), count(events, evLostLife))
	}
}

func TestStraightSparks(t *testing.T) {
	w := pool(t, "", formTinder, seaFloor...)
	afloat(w, 5)
	w.tick(run)
	y := w.here().shots[0].y
	for range 20 {
		w.tick(run)
		if s := w.here().shots[0]; s.y != y || s.vy != 0 {
			t.Fatalf("spark at %d,%d", s.y, s.vy)
		}
	}
}

func TestCurrent(t *testing.T) {
	w := pool(t, "current: 10 3\n", formSmall, seaFloor...)
	afloat(w, 5)
	place(w, 11)
	w.tick(idle)
	if w.p.vy != swimGravity+currentPull {
		t.Fatalf("speed %d above a current", w.p.vy)
	}
	afloat(w, 5)
	place(w, 13)
	w.tick(idle)
	if w.p.vy != swimGravity {
		t.Fatalf("speed %d beside the current", w.p.vy)
	}
}

func TestPartlyWater(t *testing.T) {
	// Water in the columns 10 to 20 from row 6 down.
	w := testWorld(t, formSmall, "  @", strings.Repeat("#", 100))
	w.here().def.waters = []waterDef{{10, 20, 6}}
	if w.swimming() {
		t.Fatal("swims on land")
	}
	var events []event
	for range 400 {
		events = append(events, w.tick(right)...)
		if w.swimming() {
			break
		}
	}
	if count(events, evSplash) != 1 || !w.swimming() || w.p.vx > swimSpeed {
		t.Fatalf("splashes %d, speed %d", count(events, evSplash), w.p.vx)
	}
	// Strokes bring the player out of it, with the speed of a jump.
	left, out := false, 0
	for i := range 600 {
		events = w.tick(action{jump: i%20 < 18})
		if count(events, evSplash) == 1 && !w.swimming() && w.p.vy < 0 {
			left, out = true, w.p.vy
			break
		}
	}
	if !left || out != -jumpClasses[0].speed {
		t.Fatalf("left the water %v with %d", left, out)
	}
	top := w.p.y
	for w.p.vy < 0 {
		w.tick(jump)
		top = w.p.y
	}
	if top > 3*tileSize {
		t.Fatalf("only up to %v", tiles(top))
	}
}

func TestSurfaceOfPartialWaterAtTheTop(t *testing.T) {
	w := testWorld(t, formSmall, "  @", strings.Repeat("#", 100))
	w.here().def.waters = []waterDef{{0, 50, 0}}
	for i := range 600 {
		w.tick(action{jump: i%2 == 0})
		if w.p.y-w.p.h < tileSize {
			t.Fatalf("above row 1")
		}
	}
}
