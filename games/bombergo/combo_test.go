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

// comboRow places n bombs next to each other in row 1. The first one explodes at once.
func comboRow(t *testing.T, r *rules, n int) *world {
	t.Helper()
	w := testWorld(t, r, 1, "", "#")
	w.player.place = placeAt(1, 5)
	for i := range n {
		w.addBomb(w.cell(3+i, 1), 600, false)
	}
	w.bombs[0].fuse = 1
	return w
}

func TestComboPointsAndLevels(t *testing.T) {
	for _, c := range []struct{ bombs, level int }{
		{1, 0}, {2, 0}, {3, 1}, {4, 1}, {5, 2}, {6, 2}, {7, 3}, {9, 3}, {10, 4},
	} {
		w := comboRow(t, normalRules, c.bombs)
		var ev []event
		for range 200 {
			ev = append(ev, w.tick(move{})...)
		}
		want := 0
		if c.bombs >= 2 {
			want = 100 * c.bombs * c.bombs
		}
		if w.points != want {
			t.Errorf("%d bombs give %d points, want %d", c.bombs, w.points, want)
		}
		grows := eventsOf(ev, evChain)
		if len(grows) != c.bombs-1 {
			t.Errorf("%d bombs: the chain grows %d times", c.bombs, len(grows))
			continue
		}
		if c.bombs >= 2 {
			if last := grows[len(grows)-1]; last.n != c.bombs || int(last.typ) != c.level {
				t.Errorf("%d bombs: x%d at level %d, want level %d", c.bombs, last.n, last.typ, c.level)
			}
		}
	}
}

func TestComboEndsWithTheLastFlame(t *testing.T) {
	w := comboRow(t, normalRules, 3)
	for range 300 {
		n := w.n
		if len(eventsOf(w.tick(move{}), evChainEnd)) == 0 {
			continue
		}
		for i := range w.w * w.h {
			if w.flames[i] > 0 {
				t.Fatalf("the chain ends in tick %d while a flame burns", n)
			}
		}
		// The last bomb explodes 8 ticks after the first, and its flames burn for 32 ticks.
		if first := 0; n < first+8+32 || n > first+8+32+8 {
			t.Errorf("the chain ends in tick %d", n)
		}
		return
	}
	t.Fatal("the chain never ends")
}

func TestComboKills(t *testing.T) {
	w := comboRow(t, normalRules, 3)
	for _, x := range []int{3, 5} {
		putEnemy(w, typePuff, x, 2).wait = 1000
	}
	ticks(w, 200, move{})
	// Two Puffs within 60 ticks give 100 and 200, the chain 100*3*3 + 200*3*2.
	if want := 100 + 200 + 900 + 1200; w.points != want {
		t.Errorf("%d points, want %d", w.points, want)
	}
}

func TestComboThroughFire(t *testing.T) {
	w := comboRow(t, normalRules, 1)
	for x := 4; x <= 7; x++ {
		exGround(w, groundGrass, [2]int{x, 1})
	}
	w.addBomb(w.cell(7, 1), 600, false)
	ev := ticks(w, 300, move{})
	if len(eventsOf(ev, evExplosion)) != 2 {
		t.Fatalf("the fire doesn't reach the second bomb")
	}
	if w.points != 400 {
		t.Errorf("%d points, want the 400 of a chain of 2", w.points)
	}
}

func TestComboSeparateBombs(t *testing.T) {
	w := comboRow(t, normalRules, 1)
	w.addBomb(w.cell(15, 1), 1, false)
	if ticks(w, 200, move{}); w.points != 0 {
		t.Errorf("two bombs on their own give %d points", w.points)
	}
}

func TestComboNotInClassic(t *testing.T) {
	w := comboRow(t, classicRules, 5)
	ev := ticks(w, 200, move{})
	if w.points != 0 || len(eventsOf(ev, evChain))+len(eventsOf(ev, evChainEnd)) > 0 {
		t.Errorf("Classic has a combo: %d points", w.points)
	}
}
