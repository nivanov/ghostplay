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

// testWorld builds a world on the normal arena from rows of characters, placed at the top left. Everything that
// the rows don't cover is floor, apart from the border and the pillars. A space keeps what is there.
//
//	# solid   . floor   b brick   E exit brick   P power brick   e open exit   p open power-up
//	o bomb    @ player  1-8 an enemy of that type, which doesn't wait
//
// The player is at 1, 1 without an '@'. They have the power-ups of the start, and the time is that of a stage.
func testWorld(t *testing.T, r *rules, stage int, rows ...string) *world {
	t.Helper()
	w := emptyWorld(r, kindStage, stage, startPowers(), 1)
	w.timeLeft = stageTime
	w.buildWalls()
	tiles := map[rune]tile{
		'#': tileSolid, '.': tileFloor, 'b': tileBrick, 'E': tileExitBrick, 'P': tilePowerBrick,
		'e': tileExit, 'p': tilePower, 'o': tileFloor, '@': tileFloor,
	}
	for y, row := range rows {
		for x, c := range row {
			if x >= w.w || y >= w.h {
				t.Fatalf("testWorld: %q at %d, %d is outside of the arena", c, x, y)
			}
			if c == ' ' {
				continue
			}
			isEnemy := c >= '1' && c <= '8'
			kind, ok := tiles[c]
			if !ok && !isEnemy {
				t.Fatalf("testWorld: unknown character %q", c)
			}
			w.tiles[w.cell(x, y)] = kind
			switch {
			case isEnemy:
				putEnemy(w, enemyType(c-'0'), x, y)
			case c == 'o':
				w.addBomb(w.cell(x, y), fuseTicks, false)
			case c == '@':
				w.player.place = placeAt(x, y)
			}
		}
	}
	return w
}

// putEnemy puts an enemy at the center of a tile. It doesn't wait, and the caller can set its direction.
func putEnemy(w *world, t enemyType, x, y int) *enemy {
	for i := range w.enemies {
		if e := &w.enemies[i]; e.typ == noEnemy {
			*e = enemy{place: placeAt(x, y), typ: t, dir: dirRight}
			return e
		}
	}
	panic("putEnemy: no place left")
}

// ticks runs a number of ticks with the same move, and returns all events.
func ticks(w *world, n int, in move) []event {
	var all []event
	for range n {
		all = append(all, w.tick(in)...)
	}
	return all
}

// wantEvent returns the first event of a kind, and fails the test if there is none.
func wantEvent(t *testing.T, events []event, kind eventKind) event {
	t.Helper()
	i := slices.IndexFunc(events, func(e event) bool { return e.kind == kind })
	if i < 0 {
		t.Fatalf("no event of kind %d in %v", kind, events)
	}
	return events[i]
}

// eventsOf returns the events of a kind.
func eventsOf(events []event, kind eventKind) []event {
	return slices.DeleteFunc(slices.Clone(events), func(e event) bool { return e.kind != kind })
}

// ticksUntil runs ticks without a move until an event of a kind comes, and returns the number of the tick in
// which it came. It fails the test after the limit.
func ticksUntil(t *testing.T, w *world, kind eventKind, limit int) int {
	t.Helper()
	for range limit {
		n := w.n
		if len(eventsOf(w.tick(move{}), kind)) > 0 {
			return n
		}
	}
	t.Fatalf("no event of kind %d in %d ticks", kind, limit)
	return 0
}
