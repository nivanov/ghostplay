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

// This file checks that the bot doesn't get stuck.

// TestBotKicks checks that the bot kicks what it has dazzled, and doesn't throw at it again and again.
func TestBotKicks(t *testing.T) {
	rounds, err := loadRounds()
	if err != nil {
		t.Fatal(err)
	}
	seeds := 6
	if testing.Short() {
		seeds = 1
	}
	for _, r := range rounds {
		t.Run(r.name, func(t *testing.T) {
			t.Parallel()
			for seed := range uint64(seeds) {
				w, b := newWorld(r, seed), newBot(seed)
				dazzles := map[int]int{} // Of each creature since its last kick.
				last, most, gap := 0, 0, 0
				for tick := 0; tick < winMaxTicks && w.phase != phaseWon && w.phase != phaseLost; tick++ {
					left := w.creaturesLeft()
					for _, e := range w.tick(b.next(w)) {
						switch e.kind {
						case evDazzle:
							dazzles[e.id]++
							most = max(most, dazzles[e.id])
						case evKick, evTake, evWake, evKill:
							delete(dazzles, e.id)
						case evRestart:
							clear(dazzles)
						}
					}
					if w.creaturesLeft() != left {
						gap, last = max(gap, tick-last), tick
					}
				}
				if most > 2 || gap > 45*ticksPerSecond || w.phase != phaseWon {
					t.Errorf("seed %d: %d dazzles in a row, %d s without a creature, phase %d, %d left",
						seed, most, gap/ticksPerSecond, w.phase, w.creaturesLeft())
				}
			}
		})
	}
}
