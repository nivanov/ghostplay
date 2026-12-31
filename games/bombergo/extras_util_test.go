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

// exWorld is a world of the Normal mode, or of the given rules, with the kick and throw power-ups.
func exWorld(t *testing.T, stage int, rows ...string) *world {
	t.Helper()
	w := testWorld(t, normalRules, stage, rows...)
	w.powers.Kick, w.powers.Throw = true, true
	return w
}

// exGround sets the ground of tiles.
func exGround(w *world, g ground, xy ...[2]int) {
	for _, p := range xy {
		w.extras.ground[w.cell(p[0], p[1])] = g
	}
}

// exUnits returns a place in units.
func exUnits(p place) (int, int) { return p.x*tileUnit + p.u, p.y*tileUnit + p.v }

// exBoss returns a boss fight without bricks, hidden power-ups and belts.
func exBoss(t *testing.T, world int) *world {
	t.Helper()
	p := startPowers()
	p.Bombs, p.Flame = bossMinBombs, bossMinFlame
	w := newBossWorld(normalRules, world*10, p, 7, 0)
	for i := range w.w * w.h {
		if w.tiles[i] == tileBrick {
			w.tiles[i] = tileFloor
		}
		w.extras.ground[i] = groundPlain
	}
	return w
}

// exWarn ticks a boss fight until the next warning, with a player who nothing can kill.
func exWarn(t *testing.T, w *world) event {
	t.Helper()
	for range 2000 {
		w.powers.Mystery = mysteryTicks
		if ev := eventsOf(w.tick(move{}), evBossWarns); len(ev) > 0 {
			w.powers.Mystery = 0
			return ev[0]
		}
	}
	t.Fatal("the boss never warns")
	return event{}
}

// exAimed returns the tiles of an attack.
func exAimed(w *world) map[[2]int]bool {
	m := map[[2]int]bool{}
	for i := range w.w * w.h {
		if w.extras.aim[i] != 0 {
			x, y := w.xy(i)
			m[[2]int{x, y}] = true
		}
	}
	return m
}
