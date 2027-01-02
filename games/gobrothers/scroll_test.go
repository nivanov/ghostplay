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

func longFloor(spawns string) []string {
	return []string{spawns, strings.Repeat("#", 120)}
}

func TestScrollFollowsAndNeverReturns(t *testing.T) {
	w := testWorld(t, formSmall, longFloor("  @")...)
	last := 0
	for range 200 {
		w.tick(run)
		if w.scroll < last {
			t.Fatal("scrolled back")
		}
		last = w.scroll
		if want := max(w.p.x-scrollLead, 0); w.scroll != want {
			t.Fatalf("scroll is %d with the player at %d", w.scroll, w.p.x)
		}
	}
	steps(w, left, 400)
	if w.scroll < last || w.p.x != w.scroll || w.p.vx != 0 {
		t.Errorf("player at %d, scroll %d, before %d", w.p.x, w.scroll, last)
	}
}

func TestScrollStopsAtTheEnd(t *testing.T) {
	w := testWorld(t, formSmall, longFloor("  @")...)
	w.p.x = (w.here().def.width - 3) * tileSize
	w.tick(idle)
	if w.scroll != w.maxScroll() {
		t.Errorf("scroll is %d, want %d", w.scroll, w.maxScroll())
	}
}

func TestEnemiesWakeAt18Tiles(t *testing.T) {
	w := testWorld(t, formSmall, longFloor("  @                           c")...)
	e := &w.here().enemies[0]
	w.tick(idle)
	if e.state != stateAsleep {
		t.Fatal("awake from the start")
	}
	w.scroll = e.x - wakeDistance
	w.tick(idle)
	if e.state != stateAsleep {
		t.Fatal("awake at 18 tiles")
	}
	w.scroll++
	w.tick(idle)
	if e.state != stateWalking {
		t.Fatal("asleep below 18 tiles")
	}
}

func TestEnemiesAreRemovedBehindTheView(t *testing.T) {
	w := testWorld(t, formSmall, longFloor("  @        c")...)
	w.tick(idle)
	e := w.here().enemies[0]
	for _, c := range []struct {
		behind, left int
	}{{dropDistance - enemySpeed, 1}, {dropDistance + 1, 0}} {
		d := w.clone()
		d.scroll = e.x - enemySpeed + c.behind
		d.p.x = d.scroll + tileSize
		d.tick(idle)
		if n := len(d.here().enemies); n != c.left {
			t.Errorf("%d subs behind the view: %d enemies", c.behind, n)
		}
	}
}

func TestKickedShellIsRemovedFarAhead(t *testing.T) {
	w := testWorld(t, formSmall, longFloor("  @  f")...)
	e := &w.here().enemies[0]
	e.state, e.dir = stateKicked, 1
	e.x = shellDrop - 2*shellSpeed
	w.tick(idle)
	w.tick(idle)
	if len(w.here().enemies) != 1 {
		t.Fatal("removed at 20 tiles")
	}
	w.tick(idle)
	if len(w.here().enemies) != 0 {
		t.Fatal("not removed beyond 20 tiles")
	}
}

func TestEnemiesBelowTheLevelAreRemoved(t *testing.T) {
	w := testWorld(t, formSmall, "  @    c", "####", "")
	steps(w, idle, 120)
	if len(w.here().enemies) != 0 {
		t.Error("the enemy that fell out is still there")
	}
}
