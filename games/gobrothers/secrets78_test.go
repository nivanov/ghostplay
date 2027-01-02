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

// The secrets of worlds 7 and 8. The bonus rooms are tried by TestRooms.

// Each hidden life of worlds 7 and 8 can be found and caught.
func TestHiddenLivesLate(t *testing.T) {
	for _, s := range []struct {
		level string
		at    point // The hidden block.
		from  point // Where the player starts.
	}{
		{"7-1", point{74, 0}, point{62, 9}},
		{"7-3", point{106, 3}, point{103, 10}},
		{"8-2", point{122, 5}, point{114, 8}},
	} {
		t.Run(s.level, func(t *testing.T) {
			t.Parallel()
			lv, err := loadLevel(s.level)
			if err != nil {
				t.Fatal(err)
			}
			w := newWorld(lv, 1, newPlayerState(), 1)
			if w.here().tileAt(s.at.col, s.at.row) != tileHiddenLife {
				t.Fatalf("no hidden life at %d %d", s.at.col, s.at.row)
			}
			place(w, s.from.col)
			w.p.y, w.p.onGround = (s.from.row+1)*tileSize, true
			w.setScroll(w.p.x - scrollLead)
			w.areas[0].enemies = nil // Only the place is tried here.
			found, ok := searchTo(w, point{s.at.col, s.at.row + 3}, func(w *world) bool {
				return w.here().tileAt(s.at.col, s.at.row) != tileHiddenLife
			})
			if !ok {
				t.Fatal("the block can't be hit")
			}
			if _, ok := searchTo(found, point{s.at.col + 4, s.at.row + 3}, func(w *world) bool {
				return w.ps.lives > startLives
			}); !ok {
				t.Error("the life can't be caught")
			}
		})
	}
}
