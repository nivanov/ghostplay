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
	"math/rand/v2"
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

func TestLavaSteps(t *testing.T) {
	for _, tt := range []struct {
		name  string
		steps [][]string // The rows at the start and after each step.
	}{
		{"flows left, first the left cells", [][]string{
			{"  1234%"},
			{" 2341 %"},
			{"3412  %"},
			{"4123  %"},
		}},
		{"doesn't flow right", [][]string{
			{"#1   "},
			{"#2   "},
			{"#3   "},
		}},
		{"falls to the bottom in one step, with a phase for each row", [][]string{
			{"#1", "# ", "# "},
			{"# ", "# ", "#4"},
		}},
		{"falls after it has moved left", [][]string{
			{"  1", " %#", " ##"},
			{" 2 ", " %#", " ##"},
			{"3  ", " %#", " ##"}, // This column was already done.
			{"   ", " %#", "2##"},
		}},
		{"lava on lava disappears", [][]string{
			{"#1", "#1"},
			{"# ", "#3"},
		}},
		{"is held by floors, ladders, yams and walls", [][]string{
			{"#1#1#1#1", "#^#[#$#%"},
			{"#2#2#2#2", "#^#[#$#%"},
		}},
		{"is stopped on the left by floors, ladders, yams and walls", [][]string{
			{"^1", "##"},
			{"^2", "##"},
		}},
		{"is stopped by a ladder", [][]string{{"]1"}, {"]2"}}},
		{"is stopped by a yam", [][]string{{"$1"}, {"$2"}}},
		{"is stopped by a brick", [][]string{{"%4"}, {"%1"}}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			w := newTestWorld(t, tt.steps[0]...)
			for i, want := range tt.steps {
				if i > 0 {
					w.moveLava()
				}
				for j, r := range want {
					if got := row(w, mapH-1-len(want)+j, len(r)); got != r {
						t.Errorf("step %d, row %d = %q, want %q", i, j, got, r)
					}
				}
			}
		})
	}
}

func TestLavaMovesEveryFourthTick(t *testing.T) {
	w := newTestWorld(t, "PP       1")
	for i := 1; i <= 8; i++ {
		w.tick(actNone)
		if want, got := cellLava1+cell(i/4), w.cells[10-i/4][14]; got != want {
			t.Errorf("tick %d: cell = %v, want %v", i, got, want)
		}
	}
}

func TestLavaFillsHole(t *testing.T) {
	w := newTestWorld(t, "PP %4#")
	play(w, actShootRight, 6) // The hole is there from tick 6 on, and the lava moves in ticks 8 and 12.
	if w.numHoles != 1 {
		t.Fatal("no hole")
	}
	play(w, actNone, 2)
	if got := row(w, 14, 6); got != "   2 #" || w.numHoles != 0 {
		t.Fatalf("row = %q, holes = %d", got, w.numHoles)
	}
	play(w, actNone, holeTicks+10)
	if got := row(w, 14, 6); got[3:] != "  #" {
		t.Errorf("row = %q, the brick should be gone", got)
	}
}

func TestLavaKillsPlayer(t *testing.T) {
	w := newTestWorld(t, "#PP12#")
	kinds := play(w, actNone, 4) // One lava cell isn't enough.
	if w.state != statePlaying || len(kinds) != 0 {
		t.Fatalf("state = %v, events = %v", w.state, kinds)
	}
	kinds = play(w, actNone, 4)
	if w.state != stateDied || !slices.Equal(kinds, []eventKind{evPlayerDied}) {
		t.Errorf("state = %v, events = %v", w.state, kinds)
	}
}

// TestLavaOfMaps checks that the lava of the maps stays where it is until the player shoots.
func TestLavaOfMaps(t *testing.T) {
	levels, err := embeddedLevels()
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range levels {
		w := newWorld(l, rand.New(rand.NewPCG(1, 2)))
		for range 1000 {
			w.moveLava()
		}
		for x := range mapW {
			for y := range mapH {
				if l.cells[x][y].is(isLava) != w.cells[x][y].is(isLava) {
					t.Fatalf("%s: the lava has moved at (%d, %d)", l.name, x, y)
				}
			}
		}
	}
}
