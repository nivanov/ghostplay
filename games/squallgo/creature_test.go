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

import "testing"

// creatureDive starts a dive of a creature at (x, y) with the skiff in the middle.
func creatureDive(k creatureKind, x, y int) (*world, *creature) {
	w := rulesWorld()
	w.skiff.safe = 1 << 30
	rulesAdd(w, k, x, y)
	c := &w.creatures[len(w.creatures)-1]
	c.ring, c.slot = 0, 0
	w.slots[0], w.rings[0], w.ringsY[0] = 6, ringRadiusX[0], ringRadiusY[0]
	w.warn(c)
	return w, c
}

// creatureStep runs the creatures and timers only, so that slots don't move a warning creature.
func creatureStep(w *world, n int) {
	for range n {
		w.stepCreatures()
		w.stepTimers()
	}
}

func TestCreatureWarnings(t *testing.T) {
	for _, k := range []creatureKind{drizzlet, gustling, murk, hailback} {
		wait := warnTicks
		if k == hailback {
			wait = warnHailback
		}
		w, c := creatureDive(k, 20, 20)
		creatureStep(w, wait)
		if c.state != stWarning || c.pos != (vec{toFix(20), toFix(20)}) {
			t.Fatalf("kind %d left early", k)
		}
		creatureStep(w, 1)
		if c.state != stDiving {
			t.Errorf("kind %d didn't dive", k)
		}
	}
}

// TestCreatureDivesFromBothSides compares the place after one second with
// expected dots, and the mirrored dive with it.
func TestCreatureDivesFromBothSides(t *testing.T) {
	want := map[creatureKind][2]int{drizzlet: {34, 52}, gustling: {15, 32}, murk: {25, 39}, hailback: {20, 72}}
	for k, p := range want {
		var got [2]vec
		for side, x := range []int{20, 76} {
			w, c := creatureDive(k, x, 20)
			creatureStep(w, warnHailback+1)
			c.state, c.timer = stWarning, warnHailback
			c.pos, c.brain.side = vec{toFix(x), toFix(20)}, 0
			creatureStep(w, 1+tickRate)
			got[side] = c.pos
		}
		if got[0].x.dots() != p[0] || got[0].y.dots() != p[1] {
			t.Errorf("kind %d: (%d, %d), want %v", k, got[0].x.dots(), got[0].y.dots(), p)
		}
		if d := got[0].x + got[1].x - toFix(96); absFix(d) > toFix(1) || absFix(got[0].y-got[1].y) > toFix(1) {
			t.Errorf("kind %d: not mirrored: %v %v", k, got[0], got[1])
		}
	}
}

func TestCreatureSteeringEndsAt58(t *testing.T) {
	w, c := creatureDive(drizzlet, 10, 20)
	creatureStep(w, warnTicks+1)
	for c.state == stDiving && c.pos.y < toFix(steerFloor) {
		creatureStep(w, 1)
	}
	heading := c.brain.heading
	for c.state == stDiving {
		w.skiff.x = toFix(92)
		creatureStep(w, 1)
		if c.brain.heading != heading {
			t.Fatal("steers below 58")
		}
	}
	if c.state != stReturning || c.pos.y >= 0 {
		t.Fatalf("state %d at %d: not back from the top", c.state, c.pos.y.dots())
	}
}

func TestCreatureSteeringRate(t *testing.T) {
	for _, over := range []bool{false, true} {
		w, c := creatureDive(drizzlet, 10, 10)
		w.overloaded, w.skiff.x = over, toFix(92)
		creatureStep(w, warnTicks+1+tickRate)
		want := int(degrees(steerPerSec) / tickRate * tickRate)
		if over {
			want = want * 3 / 2
		}
		if got := int(c.brain.heading); got < want*95/100 || got > want*103/100 {
			t.Errorf("overload %v: heading %d, want about %d", over, got, want)
		}
	}
}

func TestCreatureReturnsToMovedSlot(t *testing.T) {
	w, c := creatureDive(gustling, 20, 20)
	creatureStep(w, warnTicks+1)
	for i := 0; c.state != stSlot; i++ {
		if i > 20*tickRate {
			t.Fatalf("never back, state %d", c.state)
		}
		w.turned[0] += 20
		creatureStep(w, 1)
	}
	if c.pos != w.slotPos(c) {
		t.Errorf("at %v, slot at %v", c.pos, w.slotPos(c))
	}
}

func TestCreatureMurkLeavesFog(t *testing.T) {
	w, c := creatureDive(murk, 30, 20)
	creatureStep(w, warnTicks+1)
	for i := 0; c.state == stDiving && i < 600; i++ {
		creatureStep(w, 1)
	}
	if c.state != stReturning || c.pos.y != toFix(murkDepth) || len(w.fogs) != 1 {
		t.Fatalf("state %d, y %d, fogs %d", c.state, c.pos.y.dots(), len(w.fogs))
	}
	if !w.inFog(c.pos) {
		t.Error("not hidden")
	}
	w.beamW, w.beamX = beamWidth, c.pos.x
	if w.inFog(c.pos) {
		t.Error("hidden in the beam")
	}
	creatureStep(w, fogTicks)
	if len(w.fogs) != 0 {
		t.Error("fog stays")
	}
}

func TestCreatureHailbackBreaks(t *testing.T) {
	for _, diving := range []bool{false, true} {
		w, c := creatureDive(hailback, 48, 30)
		if diving {
			creatureStep(w, warnHailback+1)
		}
		c.health = 1
		w.shotHits(shot{pos: c.pos})
		if got := len(w.hail); (got == 3) != diving {
			t.Fatalf("diving %v: %d stones", diving, got)
		}
		if diving && (w.hail[0].vel.x >= 0 || w.hail[1].vel.x != 0 || w.hail[2].vel.x <= 0) {
			t.Error("wrong angles")
		}
	}
}

func TestCreatureDrizzletShootsOnce(t *testing.T) {
	w, _ := creatureDive(drizzlet, 20, 10)
	w.events = w.events[:0]
	creatureStep(w, 400)
	if n := rulesCount(w.events, evEnemyShot); n != 1 {
		t.Errorf("%d shots", n)
	}
}

func TestCreatureGustPushes(t *testing.T) {
	w, c := creatureDive(gustling, 30, 20)
	creatureStep(w, warnTicks+1)
	pushed := false
	for c.state == stDiving {
		creatureStep(w, 1)
		if w.skiff.push != 0 {
			pushed = true
			if c.pos.y <= toFix(gustBelow) || absFix(c.pos.x-w.skiff.x) > toFix(gustReach) ||
				(w.skiff.push > 0) != (w.skiff.x >= c.pos.x) {
				t.Fatalf("push %d at %d, %d", w.skiff.push, c.pos.x.dots(), c.pos.y.dots())
			}
		}
		if c.pos.y > toFix(steerFloor) {
			t.Fatalf("loop below 58: %d", c.pos.y.dots())
		}
	}
	if !pushed {
		t.Error("never pushed")
	}
}
