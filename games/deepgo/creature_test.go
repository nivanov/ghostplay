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

// way runs n ticks and returns the cells of a creature, one for each new cell.
func way(w *world, id, n int) (cells []pos, ticks []int) {
	at := w.creatures[id].at
	for i := range n {
		w.tick(action{})
		if to := w.creatures[id].at; to != at {
			at = to
			cells, ticks = append(cells, at), append(ticks, i)
		}
	}
	return cells, ticks
}

func TestSnufflerWay(t *testing.T) {
	// Up and left are as short as left and up: up comes first.
	w := simWorld("@ ", "  s")
	w.cells[1][3] = cellAir
	cells, ticks := way(w, 0, 9)
	if !slices.Equal(cells, []pos{{3, 1}, {2, 1}}) || !slices.Equal(ticks, []int{4, 8}) {
		t.Errorf("%v %v", cells, ticks)
	}
}

func TestSnufflerGnaws(t *testing.T) {
	w := simWorld("@..s")
	s := &w.creatures[0]
	for i := range gnawWait - 1 {
		if w.tick(action{}); s.ticks != 0 {
			t.Fatalf("moves in tick %d", i)
		}
	}
	ev := w.tick(action{})
	if find(t, ev, evGnaw).at != (pos{3, 1}) || !s.gnaws {
		t.Fatalf("%v", ev)
	}
	ev = tickN(w, gnawTicks-1, action{})
	if count(ev, evGnawed) != 0 {
		t.Fatal("too fast")
	}
	ev = w.tick(action{})
	if count(ev, evGnawed) != 1 || w.at(pos{3, 1}) != cellAir || s.at != (pos{3, 1}) || count(ev, evGnaw) != 1 {
		t.Errorf("%v", ev)
	}
}

func TestBurr(t *testing.T) {
	w := simWorld("#####@", "b   ##", "######")
	cells, ticks := way(w, 0, 22)
	want := []pos{{2, 2}, {3, 2}, {4, 2}, {3, 2}, {2, 2}, {1, 2}, {2, 2}}
	if !slices.Equal(cells, want) || ticks[0] != burrTicks || ticks[1] != 2*burrTicks {
		t.Errorf("%v %v", cells, ticks)
	}
	// At a junction all ways are taken, but never the way back.
	seen := map[pos]bool{}
	for seed := range uint64(60) {
		w := newWorld(simRound("## ##@", "b   ##", "## ###"), seed)
		cells, _ := way(w, 0, 10)
		if cells[1] != (pos{3, 2}) {
			t.Fatalf("%v", cells)
		}
		seen[cells[2]] = true
	}
	if len(seen) != 3 || seen[pos{2, 2}] {
		t.Errorf("ways %v", seen)
	}
}

func TestBurrsHeadOn(t *testing.T) {
	w := simWorld("b b#@")
	for range 40 {
		w.tick(action{})
		a, b := w.creatures[0], w.creatures[1]
		if a.at == b.at || a.to == b.to || a.to == b.at || b.to == a.at {
			t.Fatalf("%v %v", a.mover, b.mover)
		}
	}
}

func TestWeaver(t *testing.T) {
	w := simWorld("#########################@", "w                        #")
	w.cells[1][26] = cellRock
	ev := tickN(w, weaverTicks*3, action{})
	if count(ev, evWeave) != 0 {
		t.Fatal("web too early")
	}
	ev = w.tick(action{})
	if e := find(t, ev, evWeave); e.at != (pos{3, 2}) || w.at(e.at) != cellWeb {
		t.Errorf("%v", e)
	}
	tickN(w, 2000, action{})
	if w.webs != maxWebs {
		t.Errorf("%d webs", w.webs)
	}
}

func TestFilchKeepsAway(t *testing.T) {
	for _, rows := range []string{"@ f           ", "@          f  "} {
		w := simWorld(rows)
		tickN(w, 60, action{})
		if d := w.creatures[0].at.x - w.player.at.x; d != filchKeeps {
			t.Errorf("%q: %d cells away", rows, d)
		}
	}
}

func TestFilchTakesLantern(t *testing.T) {
	w := simWorld("@           ", "##### ######", "##### ######", "#####f######")
	w.tick(throwRight)
	ev := until(t, w, evSteal, 30)
	f := &w.creatures[0]
	if w.lantern.state != lanternTaken || f.mood != moodAwake {
		t.Fatalf("%v", ev)
	}
	// It runs from the player and takes 4 ticks for a step.
	start := f.at
	tickN(w, 20, action{})
	if f.at.x <= start.x || f.ticks != 0 && f.ticks != thiefStep || w.lantern.at != f.at {
		t.Fatalf("at %v from %v, %d ticks", f.at, start, f.ticks)
	}
	ev = until(t, w, evDrop, thiefTicks)
	until(t, w, evCatch, 30)
	if w.time > 200 {
		t.Error("too late")
	}
}

func TestTouchThief(t *testing.T) {
	w := simWorld("@f#")
	w.lantern = lantern{state: lanternTaken, at: pos{2, 1}, thief: 0}
	ev := w.tick(goRight)
	if w.lantern.state != lanternHeld || w.creatures[0].mood != moodDazzled || w.phase != phasePlays || count(ev, evCatch) != 1 {
		t.Fatalf("%v", ev)
	}
	// The next step kicks.
	if find(t, w.tick(goRight), evKick).id != 0 {
		t.Error("no kick")
	}
}

func TestThiefKilledGivesLanternBack(t *testing.T) {
	w := simWorld("@    f%  s#")
	w.lantern = lantern{state: lanternTaken, at: pos{6, 1}, thief: 0}
	freeze(w, 1)
	w.light(pos{7, 1}, w.newChain())
	until(t, w, evKill, 3)
	until(t, w, evCatch, 30)
}

func TestContact(t *testing.T) {
	// Swapping cells.
	w := simWorld("@s#")
	w.walk(&w.creatures[0], dirLeft, burrTicks)
	tickN(w, 3, goRight)
	if w.phase != phaseDead {
		t.Error("alive after a swap")
	}
}

func TestAnger(t *testing.T) {
	w := simWorld("@####s .")
	w.time = 45*ticksPerSecond - 2
	if w.angerIn() != 2 {
		t.Fatalf("angerIn %d", w.angerIn())
	}
	ev := tickN(w, 2, action{})
	if w.anger != 1 || find(t, ev, evAnger).n != 1 || w.angerIn() != 0 {
		t.Fatalf("anger %d", w.anger)
	}
	c := &w.creatures[0]
	c.look = dirRight
	for kind, want := range map[int]int{snufflerTicks: 3, burrTicks: 3, weaverTicks: 4, gnawTicks: 11} {
		w.walk(c, dirRight, kind)
		if c.ticks != want {
			t.Errorf("%d ticks become %d", kind, c.ticks)
		}
	}
	c.mover = mover{at: c.at, to: c.at}
	w.time = 75*ticksPerSecond - 1
	ev = w.tick(action{})
	if w.anger != 2 || find(t, ev, evAnger).n != 2 {
		t.Fatalf("anger %d", w.anger)
	}
	// Without a way to the player, a Snuffler gnaws at once now.
	w = simWorld("@..s")
	w.anger = 2
	if w.tick(action{}); !w.creatures[0].gnaws {
		t.Error("waits")
	}
}
