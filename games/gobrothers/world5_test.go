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

// The secret of world 5 is found by a scripted search.

// reach plays on from w until goal is true.
func reach(t *testing.T, w *world, at point, what string, goal func(*world) bool) *world {
	t.Helper()
	n, ok := searchTo(w, at, goal)
	if !ok {
		col, row := cellOf(w)
		t.Fatalf("%s: not reached from column %d row %d of %s", what, col, row, w.here().def.name)
	}
	return n
}

func secretStart(t *testing.T, id string) *world {
	t.Helper()
	lv, err := loadLevel(id)
	if err != nil {
		t.Fatal(err)
	}
	return newWorld(lv, 1, newPlayerState(), 1)
}

// inArea reports whether the player plays in the area of a name.
func inArea(name string) func(*world) bool {
	return func(w *world) bool { return w.here().def.name == name && w.status == statusPlay }
}

// The second warp is in a room below the room below 5-2.
func TestWarpBelow52(t *testing.T) {
	w := secretStart(t, "5-2")
	// The recorded win brings the player near the first flue.
	v, err := loadWin("5-2", 1)
	if err != nil {
		t.Fatal(err)
	}
	w = newWorld(w.lv, v.seed, newPlayerState(), 1)
	for _, in := range v.actions {
		if w.p.midX() >= 86*tileSize {
			break
		}
		w.tick(in)
	}
	w = reach(t, w, point{94, 7}, "the room below", inArea("cellar"))
	w = reach(t, w, point{7, 8}, "the hidden block", func(w *world) bool { return w.here().tileAt(7, 7) == tilePlain })
	w = reach(t, w, point{3, 4}, "the shelf", func(w *world) bool { return w.p.onGround && w.p.y == 5*tileSize })
	w = reach(t, w, point{1, 2}, "the warp room", inArea("seven"))
	w = reach(t, w, point{7, 7}, "the warp", func(w *world) bool { return w.status == statusWon })
	if got := w.nextLevel(); got != "7-1" {
		t.Errorf("next level %s, not 7-1", got)
	}
}
