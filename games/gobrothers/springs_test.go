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

import "testing"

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

// springThrow drops the player onto a spring and presses jump a number of ticks
// after the landing, never if it is negative. It returns the height of the
// throw in tiles and whether the high one was counted.
func springThrow(t *testing.T, press int) (height float64, high bool) {
	t.Helper()
	w := testWorld(t, formSmall, "  @  y", "##########")
	place(w, 5)
	w.p.y, w.p.onGround = 10*tileSize, false
	until(t, w, idle, 100, func() bool { return w.p.spring == 1 })
	floor, top := w.p.y, w.p.y
	var events []event
	for i := 1; i < 200; i++ {
		in := action{jump: i == press}
		events = append(events, w.tick(in)...)
		top = min(top, w.p.y)
		if w.p.spring > 0 && (w.p.y != floor || w.springDepth() < 0 || w.springDepth() > springTicks/2*unit) {
			t.Fatalf("tick %d on the spring: y %d, depth %d", i, w.p.y, w.springDepth())
		}
		if i > springTicks && w.p.spring > 0 {
			break
		}
	}
	if count(events, evSpring) < 1 {
		t.Fatal("no throw")
	}
	for _, e := range events {
		if e.kind == evSpring {
			return tiles(floor - top), e.a == 1
		}
	}
	return 0, false
}

func TestSpringHeights(t *testing.T) {
	height, high := springThrow(t, -1)
	near(t, "low throw", height, springLowTiles, 0.1)
	if high {
		t.Error("high without a press")
	}
	// 8 ticks around the middle of the 16.
	for press := 1; press <= springTicks; press++ {
		want := press >= 4 && press < 4+springWindow
		height, high = springThrow(t, press)
		if high != want {
			t.Errorf("press %d ticks after the landing: high %v", press, high)
		}
		if want {
			near(t, "high throw", height, springHighTiles, 0.1)
		}
	}
}
