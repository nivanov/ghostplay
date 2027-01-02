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

// stormFull returns a stage with all creatures in their slots, and no dives.
func stormFull(t *testing.T, n int) *world {
	t.Helper()
	st, err := loadStage(n)
	if err != nil {
		t.Fatal(err)
	}
	w := newWorld(st, 1, skiffState{})
	for i := range w.creatures {
		w.creatures[i].state = stSlot
	}
	w.phase, w.diveWait, w.crownTimer, w.skiff.safe = phAttack, -1<<30, -1<<30, 1<<30
	w.placeSlots()
	return w
}

func stormNumbers() []int {
	var all []int
	for n := 1; n <= 30; n++ {
		if n%3 != 0 {
			all = append(all, n)
		}
	}
	return all
}

func TestStormNoOverlapAndInField(t *testing.T) {
	for _, n := range stormNumbers() {
		w := stormFull(t, n)
		for tick := range 60 * tickRate {
			w.tick(action{})
			for i := range w.creatures {
				a := creatureBox(&w.creatures[i])
				if a.x < 0 || a.y < 0 || a.x+a.w > fieldW || a.y+a.h > fieldH {
					t.Fatalf("stage %d, tick %d: %v leaves the field", n, tick, a)
				}
				for j := range i {
					if b := creatureBox(&w.creatures[j]); a.hits(b) {
						t.Fatalf("stage %d, tick %d: %v on %v (rings %d, %d)", n, tick, a, b, w.creatures[i].ring, w.creatures[j].ring)
					}
				}
			}
		}
	}
}

func TestStormSlotsKeepTheirAngles(t *testing.T) {
	w := stormFull(t, 2)
	for range 500 {
		w.tick(action{})
	}
	for _, c := range w.creatures {
		if c.pos != w.slotPos(&c) {
			t.Fatalf("creature %d is not in its slot", c.id)
		}
	}
	if w.turned[0] <= 0 || w.turned[1] >= 0 {
		t.Errorf("turned %v: inner is clockwise, middle counterclockwise", w.turned)
	}
}

func TestStormCrownKilled(t *testing.T) {
	w := stormFull(t, 2)
	w.tick(action{})
	speed := func() int64 {
		a := w.spin[1]
		w.tick(action{})
		return w.spin[1] - a
	}
	before := speed()
	w.events = w.events[:0]
	for i := range w.creatures {
		if w.creatures[i].kind == stormcrown {
			w.kill(i, 0)
			break
		}
	}
	if rulesCount(w.events, evCrownKilled) != 1 {
		t.Fatal("no event")
	}
	angle, eye := w.turned, w.eye
	w.diveWait = 1 << 20
	ev := rulesRun(w, crownStill-1, action{})
	if w.turned != angle || w.eye != eye || rulesCount(ev, evWarning) != 0 {
		t.Fatal("the storm didn't stand still")
	}
	if ev = rulesRun(w, 1, action{}); rulesCount(ev, evCrownResume) != 1 {
		t.Error("no resume")
	}
	if after := speed(); after != before*3/2 {
		t.Errorf("speed %d, before %d", after, before)
	}
}

func TestStormSixLeft(t *testing.T) {
	w := stormFull(t, 1)
	a := w.spin[1]
	w.tick(action{})
	full := w.spin[1] - a
	w.creatures = w.creatures[:fewLeft]
	a = w.spin[1]
	w.tick(action{})
	if w.spin[1]-a != 2*full {
		t.Error("rings don't turn twice as fast")
	}
	if w.diverLimit() != fewLeft {
		t.Errorf("limit %d", w.diverLimit())
	}
}

func TestStormCrownChooses(t *testing.T) {
	w := stormFull(t, 2)
	w.crownTimer = 0
	ev := rulesRun(w, crownEvery, action{})
	if rulesCount(ev, evCrownChooses) != 1 {
		t.Fatal("no choice")
	}
	w.diveWait = 1 << 20
	rulesRun(w, 1, action{})
	for _, c := range w.creatures {
		if c.glow != (c.state == stWarning) {
			t.Fatal("the glowing creature doesn't dive next")
		}
	}
	rulesRun(w, warnTicks, action{})
	for _, c := range w.creatures {
		want := crownShots
		if c.kind == drizzlet {
			want++
		}
		if c.glow && c.brain.shots != want {
			t.Errorf("%d shots", c.brain.shots)
		}
	}
}

func TestStormOrderAndTwists(t *testing.T) {
	for _, n := range stormNumbers() {
		st, err := loadStage(n)
		if err != nil {
			t.Fatal(err)
		}
		w := newWorld(st, 3, skiffState{})
		w.skiff.safe = 1 << 30
		var attacked, bells int
		for tick := 1; tick < 40*tickRate; tick++ {
			for _, e := range w.tick(action{}) {
				switch e.kind {
				case evAttackBegins:
					attacked = tick
				case evBell:
					bells++
				}
			}
		}
		if attacked == 0 || attacked > cardTicks+arriveTicks+1 {
			t.Errorf("stage %d: attack at %d", n, attacked)
		}
		if (n == 17) != (bells > 0) || (n == 14) != (w.beamW > 0) {
			t.Errorf("stage %d: bells %d, beam %d", n, bells, w.beamW)
		}
	}
}

func TestStormGustlingPairs(t *testing.T) {
	w := stormFull(t, 10)
	for i := range w.creatures {
		if k := w.creatures[i].kind; k != gustling {
			w.creatures[i].state = stArriving
		}
	}
	w.diveWait = 1 << 20
	w.events = w.events[:0]
	w.stepDives()
	var left, right int
	for _, c := range w.creatures {
		if c.state == stWarning && c.kind == gustling {
			if c.pos.x < w.eye.x {
				left++
			} else {
				right++
			}
		}
	}
	if left != 1 || right != 1 {
		t.Errorf("%d from the left, %d from the right", left, right)
	}
}
