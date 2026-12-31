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

// flight throws the lantern to the right and returns its cells until it is back.
func flight(t *testing.T, w *world) []pos {
	t.Helper()
	ev := slices.Clone(w.tick(throwRight))
	find(t, ev, evThrow)
	var way []pos
	for range 40 {
		if w.lantern.state == lanternHeld {
			return way
		}
		way = append(way, w.lantern.at)
		w.tick(action{})
	}
	t.Fatal("the lantern is not back")
	return nil
}

func TestLanternRange(t *testing.T) {
	w := simWorld("@           ")
	way := flight(t, w)
	if len(way) != 17 || way[8] != (pos{10, 1}) || way[16] != (pos{2, 1}) {
		t.Errorf("way %v", way)
	}
}

func TestLanternTurnsAndComesBack(t *testing.T) {
	tests := []struct {
		name string
		rows []string
		far  pos
	}{
		{"wall", []string{"#### ", "@   #", "#### "}, pos{4, 2}},
		{"turns up", []string{"## ##", "@  .#", "#####"}, pos{3, 1}},
		{"turns down", []string{"#####", "@  .#", "## ##"}, pos{3, 3}},
		{"two sides", []string{"## ##", "@  .#", "## ##"}, pos{3, 2}},
	}
	for _, c := range tests {
		way := flight(t, simWorld(c.rows...))
		far := pos{}
		for i, p := range way {
			if i == len(way)/2 {
				far = p
			}
		}
		if !slices.Contains(way, c.far) || c.name == "two sides" && (slices.Contains(way, pos{3, 1}) || far.y != 2) {
			t.Errorf("%s: way %v", c.name, way)
		}
	}
}

func TestLanternIntoWall(t *testing.T) {
	w := simWorld("@#")
	if way := flight(t, w); len(way) != 1 {
		t.Errorf("way %v", way)
	}
}

func TestLanternDazzles(t *testing.T) {
	w := simWorld("@  s s")
	w.tick(throwRight)
	ev := until(t, w, evDazzle, 5)
	if find(t, ev, evDazzle).id != 0 || w.lantern.state != lanternReturns || w.creatures[1].mood != moodAwake {
		t.Fatalf("%v", ev)
	}
}

func TestDazzleTime(t *testing.T) {
	w := simWorld("@ #s")
	w.dazzle(&w.creatures[0])
	for i := range dazzleTicks - 1 {
		if w.tick(action{}); w.creatures[0].mood != moodDazzled {
			t.Fatalf("awake after %d ticks", i+1)
		}
	}
	if ev := w.tick(action{}); w.creatures[0].mood != moodAwake || count(ev, evWake) != 1 {
		t.Error("still dazzled after 45 ticks")
	}
}

func TestLanternWebGasProp(t *testing.T) {
	w := simWorld("@ % ", "#   ")
	w.cells[1][2] = cellWeb
	ev := tickN(w, 1, throwRight)
	ev = append(ev, w.tick(action{})...)
	if count(ev, evBurnWeb) != 1 || count(ev, evIgnite) != 1 || w.at(pos{2, 1}) != cellAir {
		t.Errorf("web and gas: %v", ev)
	}

	w = simWorld("@ T")
	ev = tickN(w, 3, throwRight)
	if count(ev, evPropBreaks) != 1 || w.at(pos{3, 1}) != cellAir {
		t.Errorf("prop: %v", ev)
	}
}

func TestLanternStraightThroughEarth(t *testing.T) {
	w := simWorld("@      ")
	tickN(w, 6, throwRight)
	w.cells[1][3] = cellEarth // The way back is closed.
	until(t, w, evCatch, 30)
}

func TestThrowTurnsFirst(t *testing.T) {
	w := simWorld("@ ", "  ")
	w.tick(action{dir: dirDown, isThrow: true})
	if w.player.at != (pos{1, 1}) || w.player.to != w.player.at || w.lantern.at != (pos{1, 2}) {
		t.Errorf("player %v, lantern %v", w.player.at, w.lantern.at)
	}
}

// A Filch takes the lantern on its way back also out of the next cell, but not on its way out.
func TestFilchSnatchesFromTheNextCell(t *testing.T) {
	rows := []string{"@           ", "#### #######"}
	w := simWorld(rows[0], "####f#######")
	f := &w.creatures[0]
	w.lantern = lantern{state: lanternFlies, at: pos{4, 1}, dir: dirRight}
	w.tickLantern()
	if w.lantern.state != lanternFlies || f.mood != moodAwake {
		t.Fatalf("taken on the way out: %v", w.lantern)
	}
	w.lantern = lantern{state: lanternReturns, at: pos{7, 1}, dir: dirRight}
	w.tickLantern() // To 6,1, which is not next to the Filch at 5,2.
	if w.lantern.state != lanternReturns {
		t.Fatalf("taken from 2 cells away: %v", w.lantern)
	}
	w.tickLantern()
	if w.lantern.state != lanternTaken || w.lantern.thief != 0 {
		t.Fatalf("not taken: %v", w.lantern)
	}
}
