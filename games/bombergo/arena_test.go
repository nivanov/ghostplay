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

func TestArenaWalls(t *testing.T) {
	w := testWorld(t, classicRules, 1)
	numFloor := 0
	for y := range arenaH {
		for x := range arenaW {
			isSolid := x == 0 || y == 0 || x == 30 || y == 12 || x%2 == 0 && y%2 == 0
			if w.isSolid(w.cell(x, y)) != isSolid {
				t.Errorf("tile %d, %d: solid is %v", x, y, !isSolid)
			}
			if !isSolid {
				numFloor++
			}
		}
	}
	if numFloor != 249 {
		t.Errorf("%d floor tiles, want 249", numFloor)
	}
}

// checkNewStage checks the arena at the start of a stage.
func checkNewStage(t *testing.T, w *world) {
	t.Helper()
	var num [tileItem + 1]int
	for i := range w.w * w.h {
		num[w.tiles[i]]++
		x, y := w.xy(i)
		if x < 3 && y < 3 && w.tiles[i] != tileFloor && w.tiles[i] != tileSolid {
			t.Fatalf("tile %d, %d in the corner of the player is %d", x, y, w.tiles[i])
		}
	}
	if num[tileBrick] != 50+2*w.stage || num[tileExitBrick] != 1 || num[tilePowerBrick] != 1 ||
		num[tileExit]+num[tilePower]+num[tileItem] != 0 {
		t.Fatalf("stage %d has tiles %v", w.stage, num)
	}
	if w.player.place != placeAt(1, 1) {
		t.Fatalf("the player is at %+v", w.player.place)
	}
	var numTyp [numTypes]uint8
	for _, e := range w.enemies {
		if e.typ == noEnemy {
			continue
		}
		numTyp[e.typ-1]++
		if e.x < 5 || !e.isCenter() || w.tiles[w.cellOf(e.place)] != tileFloor || e.dir == dirNone {
			t.Fatalf("stage %d: enemy %+v on tile %d", w.stage, e, w.tiles[w.cellOf(e.place)])
		}
	}
	if numTyp != stages[w.stage-1].enemies {
		t.Fatalf("stage %d has enemies %v", w.stage, numTyp)
	}
}

func TestNewStage(t *testing.T) {
	for _, stage := range []int{1, 50} {
		var dirs [dirDown + 1]int
		for seed := range uint64(1000) {
			classic := newWorld(classicRules, stage, startPowers(), seed)
			normal := newWorld(normalRules, stage, startPowers(), seed)
			checkNewStage(t, classic)
			checkNewStage(t, normal)
			if classic.tiles != normal.tiles || classic.enemies != normal.enemies {
				t.Fatalf("stage %d, seed %d: the modes have different arenas", stage, seed)
			}
			for _, e := range classic.enemies {
				dirs[e.dir]++
			}
		}
		for d := dirRight; d <= dirDown; d++ {
			if dirs[d] == 0 {
				t.Errorf("stage %d: no enemy looks in direction %d", stage, d)
			}
		}
	}
}

func TestNewStageSeeds(t *testing.T) {
	a, b := newWorld(classicRules, 1, startPowers(), 7), newWorld(classicRules, 1, startPowers(), 7)
	if a.tiles != b.tiles || a.enemies != b.enemies {
		t.Error("the same seed gives different stages")
	}
	if c := newWorld(classicRules, 1, startPowers(), 8); a.tiles == c.tiles {
		t.Error("another seed gives the same arena")
	}
}

func TestBonusStage(t *testing.T) {
	for i, typ := range []enemyType{1, 2, 3, 4, 5, 6, 7, 8, 8} {
		stage := 5 * (i + 1)
		w := newBonusWorld(classicRules, stage, startPowers(), 1)
		for i := range w.w * w.h {
			if w.tiles[i] != tileFloor && w.tiles[i] != tileSolid {
				t.Fatalf("bonus stage %d has tile %d", stage, w.tiles[i])
			}
		}
		for _, e := range w.enemies {
			if e.typ != typ || e.wait != 30 {
				t.Fatalf("bonus stage after %d: enemy of type %d waits %d, want type %d", stage, e.typ, e.wait, typ)
			}
		}
	}
}

// A new enemy comes when a place gets free, the player can't die, and 30 units of time end the stage.
func TestBonusStageRules(t *testing.T) {
	w := newBonusWorld(classicRules, 5, startPowers(), 1)
	w.killEnemy(&w.enemies[0], 0)
	events := ticks(w, 249, move{})
	if w.enemies[0].dead == 0 || len(eventsOf(events, evEnemy)) != 0 {
		t.Fatalf("the place is free too early: %+v", w.enemies[0])
	}
	events = w.tick(move{})
	wantEvent(t, events, evEnemy)
	if w.numLiving() != 10 || w.enemies[0].wait != 30 {
		t.Errorf("%d enemies, the new one waits %d", w.numLiving(), w.enemies[0].wait)
	}
	events = ticks(w, 30*64-w.n-1, move{})
	if w.state != statePlaying || len(eventsOf(events, evPlayerDied)) != 0 {
		t.Fatalf("state %d before the end of the time", w.state)
	}
	wantEvent(t, w.tick(move{}), evWon)
	if w.state != stateWon {
		t.Error("the stage isn't won at the end of the time")
	}
}

func TestPlaceAndDirection(t *testing.T) {
	p := placeAt(3, 3)
	for range 8 {
		p.go1(dirRight)
	}
	if p != (place{4, 3, 0, 8}) {
		t.Errorf("after 8 units to the right: %+v", p)
	}
	p.go1(dirLeft)
	if p != (place{3, 3, 15, 8}) {
		t.Errorf("after 1 unit back: %+v", p)
	}
	for d, want := range map[direction]direction{
		dirRight: dirLeft, dirLeft: dirRight, dirUp: dirDown, dirDown: dirUp, dirNone: dirNone,
	} {
		if d.opposite() != want {
			t.Errorf("opposite of %d is %d", d, d.opposite())
		}
	}
}
