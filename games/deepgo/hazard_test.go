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

func TestGasChain(t *testing.T) {
	w := simWorld("@ %%%%%", "#....s.", "#T=    ", "######s")
	w.cells[3][3] = cellEarth
	freeze(w, 0, 1)
	w.tick(throwRight)
	var lit []int // The tick of each cell that begins to burn.
	var ev []event
	for i := 0; i < 30; i++ {
		e := w.tick(action{})
		for range count(e, evFire) {
			lit = append(lit, i)
		}
		ev = append(ev, e...)
	}
	if !slices.Equal(lit, []int{0, 0, 1, 2, 3}) {
		t.Errorf("cells lit in ticks %v", lit)
	}
	if w.at(pos{3, 1}) != cellAir || w.at(pos{4, 2}) != cellAir || w.at(pos{3, 2}) != cellAir {
		t.Error("gas or earth is still there")
	}
	if e := find(t, ev, evScore); e.n != 1 || e.points != 400 || count(ev, evScore) != 1 {
		t.Errorf("score %v", e)
	}
	if w.creatures[1].mood == moodDead || w.lives != 3 {
		t.Error("the fire went too far")
	}
}

func TestBurnTime(t *testing.T) {
	w := simWorld("@   %", "####s")
	w.light(pos{5, 1}, w.newChain())
	for i := range burnTicks - 1 {
		if w.tick(action{}); w.at(pos{5, 1}) != cellGas {
			t.Fatalf("gone after %d ticks", i+1)
		}
	}
	if w.tick(action{}); w.at(pos{5, 1}) != cellAir {
		t.Error("still burns")
	}
}

func TestFireKillsPlayer(t *testing.T) {
	w := simWorld("@%  s")
	w.light(pos{2, 1}, w.newChain())
	if w.tick(action{}); w.phase != phaseDead {
		t.Error("the player is alive next to fire")
	}
}

func TestSlabProps(t *testing.T) {
	w := simWorld("===  @", "T T   ", "      ", "s s  s", "######")
	freeze(w, 0, 1, 2)
	if len(w.slabs) != 1 || len(w.slabs[0].props) != 2 {
		t.Fatalf("slabs %v", w.slabs)
	}
	w.breakProp(pos{1, 2}, w.newChain())
	if ev := tickN(w, 20, action{}); count(ev, evSlabFalls) != 0 || w.slabs[0].state != slabRests {
		t.Fatal("falls with one prop")
	}
	kick := w.newChain()
	w.breakProp(pos{3, 2}, kick)
	for range shakeTicks - 1 {
		if w.tick(action{}); w.slabs[0].state != slabShakes {
			t.Fatal("no shaking")
		}
	}
	ev := until(t, w, evSlabLands, 10)
	ev = append(ev, tickN(w, 3, action{})...)
	if e := find(t, ev, evScore); e.n != 2 || e.points != 1200 {
		t.Errorf("score %v of %v", e, ev)
	}
	if w.at(pos{1, 4}) != cellSlab || w.at(pos{1, 1}) != cellAir || w.creatures[2].mood == moodDead {
		t.Errorf("the block is wrong: %v", w.slabs[0].cells)
	}
	if ev := tickN(w, 20, action{}); count(ev, evSlabShakes) != 0 {
		t.Error("shakes again")
	}
}

func TestDiggingUnderSlab(t *testing.T) {
	w := simWorld("==", "T.", "@.", "###s")
	ev := tickN(w, 30, goRight)
	if count(ev, evSlabShakes) != 0 || w.player.at != (pos{3, 3}) && w.player.at != (pos{2, 3}) {
		t.Errorf("player %v, %v", w.player.at, ev)
	}
}

func TestSlabKillsPlayerButNotSafe(t *testing.T) {
	w := simWorld("=  s", "@###")
	w.cells[2][1] = cellAir
	w.slabs[0].state, w.slabs[0].kick = slabFalls, w.newChain()
	safe := w.clone()
	if w.tick(action{}); w.phase != phaseDead {
		t.Error("the player is alive")
	}
	safe.player.safe = safeTicks
	tickN(safe, safeTicks, action{})
	if safe.phase != phasePlays || safe.at(pos{1, 2}) != cellAir {
		t.Error("the slab hurt a safe player")
	}
}

func TestSlabOnLantern(t *testing.T) {
	w := simWorld("#=###", "     ", "@####")
	w.cells[2][1], w.cells[3][1] = cellAir, cellAir
	w.player.mover, w.player.safe = mover{at: pos{1, 3}, to: pos{1, 3}}, 0
	w.lantern = lantern{state: lanternFlies, at: pos{2, 2}, dir: dirRight}
	w.slabs[0].state = slabFalls
	w.tickSlabs()
	if w.lantern.state != lanternReturns {
		t.Fatal("the lantern does not come back")
	}
	until(t, w, evCatch, 10)
}

// A kick that lights gas and drops a slab: one chain with all kills and the double factor.
func TestBigKick(t *testing.T) {
	w := simWorld(
		"########=####",
		"@ s s % T   #",
		"########  ###",
		"########s####",
		"#s###########",
	)
	freeze(w, 0, 1, 2, 3)
	w.player.at, w.player.to = pos{1, 2}, pos{1, 2}
	tickN(w, 3, goRight)
	var ev []event
	ev = append(ev, tickN(w, 60, action{})...)
	if count(ev, evIgnite) != 1 || count(ev, evSlabLands) != 1 || count(ev, evScore) != 1 {
		t.Fatalf("%v", ev)
	}
	if e := find(t, ev, evScore); e.n != 3 || e.points != 3000 {
		t.Errorf("score %+v", e)
	}
}

func TestNoWinWhileRunning(t *testing.T) {
	w := simWorld("@   %%%%%%s")
	freeze(w, 0)
	w.light(pos{10, 1}, w.newChain())
	ev := w.tick(action{})
	if w.creaturesLeft() != 0 || w.phase != phasePlays || count(ev, evScore) != 0 {
		t.Fatalf("phase %d, %v", w.phase, ev)
	}
	ev = tickN(w, 3, action{})
	if w.phase != phasePlays {
		return
	}
	ev = append(ev, until(t, w, evWon, 20)...)
	if find(t, ev, evScore).points != 400 {
		t.Error("no points for the fire")
	}
}

// A block that falls onto a falling block waits for it, and a step into the way of a slab stops.
func TestStackedSlabs(t *testing.T) {
	w := simWorld("==", "T ", "==", "T ", "  ", "  ")
	w.breakProp(pos{1, 4}, w.newChain())
	w.breakProp(pos{1, 2}, w.newChain())
	tickN(w, 30, action{})
	if w.at(pos{1, 6}) != cellSlab || w.at(pos{1, 5}) != cellSlab || w.at(pos{1, 1}) != cellAir {
		t.Errorf("%v %v", w.slabs[0].cells, w.slabs[1].cells)
	}
}

func TestSlabStopsStepsAndSlides(t *testing.T) {
	w := simWorld("#=##", "@  s", "####")
	freeze(w, 0)
	w.slabs[0].state, w.slabs[0].kick = slabFalls, w.newChain()
	w.player.to, w.player.ticks = pos{2, 2}, openTicks
	w.tickSlabs()
	if w.player.to != w.player.at || w.phase != phasePlays {
		t.Errorf("player %v", w.player.mover)
	}

	w = simWorld("#=##", "@ s ", "####")
	w.slabs[0].state = slabFalls
	w.kick(&w.creatures[0], dirLeft)
	w.slides[0].at = pos{2, 2}
	w.tickSlabs()
	if len(w.slides) != 0 || w.creatures[0].mood != moodDead {
		t.Error("the slide goes on")
	}
}

func TestBurningStartAfterRestart(t *testing.T) {
	w := simWorld("@    %s")
	w.tick(action{giveUp: true})
	w.light(pos{6, 1}, w.newChain())
	w.tick(action{})
	if ev := w.tick(action{}); count(ev, evKill) != 1 || w.lives != 2 {
		t.Errorf("%v", ev)
	}
}

func TestLastLifeKeepsPoints(t *testing.T) {
	w := simWorld("@   %s s")
	w.lives, w.score = 1, 9900
	w.light(pos{5, 1}, w.newChain())
	w.tick(action{})
	ev := w.tick(action{giveUp: true})
	if w.phase != phaseLost || w.lives != 0 || w.score != 10300 || count(ev, evExtraLife) != 0 {
		t.Errorf("phase %d, lives %d, score %d, %v", w.phase, w.lives, w.score, ev)
	}
}
