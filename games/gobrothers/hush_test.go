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
	"fmt"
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

// The Hush (8-4): the three doors of each of its four rooms, and its pool.

// Each door can be reached. The right one of a room lets the player go on, and
// each wrong one sets them back.
func TestHushDoors(t *testing.T) {
	lv, err := loadLevel("8-4")
	if err != nil {
		t.Fatal(err)
	}
	loops := lv.areas[0].loops
	if len(loops) != 4 {
		t.Fatalf("%d rooms, not 4", len(loops))
	}
	for i, l := range loops {
		if len(l.ways) != 3 || len(l.notes) != 3 {
			t.Fatalf("room %d: %d doors and %d notes", i+1, len(l.ways), len(l.notes))
		}
		for door := range l.ways {
			t.Run(fmt.Sprintf("room %d door %d", i+1, door+1), func(t *testing.T) {
				t.Parallel()
				w := newWorld(lv, 1, newPlayerState(), 1)
				for j := range i {
					w.areas[0].loops[j] = loopDone
				}
				place(w, l.from-3)
				w.p.y, w.p.onGround = 11*tileSize, true
				w.setScroll(w.p.x - scrollLead)
				// Only the shape of the room is tried here.
				w.areas[0].enemies = nil

				way := l.ways[door]
				at := point{l.check + 1, way[1]}
				in, ok := searchTo(w, at, func(w *world) bool {
					s := w.here().loops[i]
					_, row := cellOf(w)
					return (s == loopRight || s == loopWrong) && row >= way[0] && row <= way[1]
				})
				if !ok {
					t.Fatalf("the door can't be reached")
				}
				right := door == l.right
				if got := in.here().loops[i] == loopRight; got != right {
					t.Fatalf("the door counts as right: %v, want %v", got, right)
				}
				_, ok = searchTo(in, point{l.to + 2, way[1]}, func(w *world) bool {
					if right {
						return w.here().loops[i] == loopDone
					}
					return w.here().loops[i] == loopInside && w.p.midX() < l.check*tileSize
				})
				if !ok {
					t.Fatalf("no way out at the end of the room, right %v", right)
				}
			})
		}
	}
}

// The jellies and darts of the pool stay in its water, and the estimate of the
// bot knows the jump out of it.
func TestHushPool(t *testing.T) {
	lv, err := loadLevel("8-4")
	if err != nil {
		t.Fatal(err)
	}
	def := lv.areas[0]
	pool := def.waters[0]
	w := newWorld(lv, 1, newPlayerState(), 1)
	w.p.comet = 1 << 30 // Nothing hurts.
	place(w, pool.from+1)
	w.p.y = 11 * tileSize
	w.setScroll(w.p.x - scrollLead)
	if _, ok := newField(w, false).ticksLeft(w); !ok {
		t.Error("the bot sees no way out of the pool")
	}
	w.wake()
	fish := 0
	for range 1200 {
		w.p.comet, w.p.safe = 0, 2
		w.tick(action{})
		for _, e := range w.here().enemies {
			switch e.kind {
			case enemyJelly, enemyDartSlate, enemyDartAmber:
			default:
				continue
			}
			fish++
			col := e.midX() >> 16
			if col < pool.from || col > pool.to || e.y <= pool.row*tileSize {
				t.Fatalf("a %s left the pool: column %d, feet at %d", e.info().name, col, e.y/unit)
			}
		}
	}
	if fish == 0 {
		t.Fatal("no jelly and no dart in the pool")
	}
}
