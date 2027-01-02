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

// The secrets of worlds 1 and 2, played with the real rules.

// The way of the first warp: the vine of 2-1, the room in the clouds, the warp
// room and on to world 4. A fall out of the clouds leads back into the level.
func TestWarpOfTidewall(t *testing.T) {
	lv, err := loadLevel("2-1")
	if err != nil {
		t.Fatal(err)
	}
	var vineAt linkDef
	for _, l := range lv.areas[0].links {
		if l.kind == linkVine {
			vineAt = l
		}
	}
	clouds, warp := vineAt.area, -1
	for _, l := range lv.areas[clouds].links {
		if l.kind == linkFlue {
			warp = l.area
		}
	}
	if clouds == 0 || warp <= 0 {
		t.Fatal("no clouds or no warp room")
	}

	w := newWorld(lv, 1, newPlayerState(), 1)
	v, err := loadWin("2-1", 1)
	if err != nil {
		t.Fatal(err)
	}
	for _, in := range v.actions {
		if w.p.midX() >= (vineAt.at.col-9)*tileSize {
			break
		}
		w.tick(in)
	}
	step := func(what string, target point, goal func(*world) bool) {
		t.Helper()
		next, ok := searchTo(w, target, goal)
		if !ok {
			t.Fatalf("%s: not reached, from column %d of area %d", what, w.p.x/tileSize, w.cur)
		}
		w = next
	}
	w = growAndGrab(t, w, vineAt)
	step("up into the clouds", point{vineAt.at.col, 0}, func(w *world) bool {
		return w.cur == clouds && w.status == statusPlay
	})
	inClouds := w.clone()

	var flue linkDef
	for _, l := range lv.areas[clouds].links {
		if l.kind == linkFlue {
			flue = l
		}
	}
	step("across the clouds", point{flue.at.col - 6, 8}, func(w *world) bool {
		return w.cur == clouds && w.p.onGround && w.p.midX() >= (flue.at.col-7)*tileSize
	})
	step("into the warp room", point{flue.at.col, flue.at.row - 1}, func(w *world) bool {
		return w.cur == warp && w.status == statusPlay
	})
	step("down the last flue", point{7, 8}, func(w *world) bool { return w.status == statusWon })
	if got := w.nextLevel(); got != "4-1" {
		t.Errorf("next level %s, not 4-1", got)
	}

	// A fall: walk off the first cloud.
	f := inClouds
	for range 900 {
		if f.cur == 0 {
			break
		}
		f.tick(action{dir: 1})
	}
	for i := 0; i < 120 && !f.p.onGround; i++ {
		f.tick(action{})
	}
	if f.cur != 0 || f.status != statusPlay || !f.p.onGround {
		t.Errorf("after the fall: area %d, status %d, on ground %v", f.cur, f.status, f.p.onGround)
	}
}

// The hidden blocks and the comet of worlds 1 and 2 can be hit by a small
// player.
func TestHiddenThingsOfWorlds1And2(t *testing.T) {
	for _, s := range []struct {
		level string
		what  tile
	}{{"1-1", tileHiddenLife}, {"1-3", tileHiddenChime}, {"1-4", tileHiddenChime}, {"2-2", tileBrickComet}} {
		t.Run(s.level, func(t *testing.T) {
			t.Parallel()
			lv, err := loadLevel(s.level)
			if err != nil {
				t.Fatal(err)
			}
			i := slices.Index(lv.areas[0].tiles, s.what)
			if i < 0 {
				t.Fatal("not in the map")
			}
			col, row := i%lv.areas[0].width, i/lv.areas[0].width
			v, err := loadWin(s.level, 1)
			if err != nil {
				t.Fatal(err)
			}
			w := newWorld(lv, v.seed, newPlayerState(), 1)
			for _, in := range v.actions {
				if w.p.midX() >= (col-7)*tileSize {
					break
				}
				w.tick(in)
			}
			if _, ok := searchTo(w, point{col, row + 2}, func(w *world) bool {
				return w.cur == 0 && w.here().tileAt(col, row) == tilePlain
			}); !ok {
				t.Errorf("column %d: the block in row %d can't be hit", col, row)
			}
		})
	}
}
