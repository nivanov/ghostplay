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

// This file has the steps of the player: walking, digging and kicking.

const (
	openTicks  = 2
	earthTicks = 3
	webTicks   = 4
)

// isBlocked reports whether the player can't go into the cell at all.
func isBlocked(c cell) bool { return c == cellRock || c == cellSlab || c == cellProp }

func (w *world) tickPlayer(in action) {
	p := &w.player
	if p.ticks > 0 {
		if p.age++; p.age >= p.ticks {
			w.arrive()
		}
	}
	if p.ticks > 0 {
		return
	}
	if in.dir != dirNone {
		p.look = in.dir
	}
	if in.isThrow && w.lantern.state == lanternHeld {
		w.throw()
		return
	}
	if in.dir == dirNone {
		return
	}
	to := p.at.step(in.dir)
	c := w.at(to)
	if isBlocked(c) {
		return
	}
	if i := w.creatureAt(to); i >= 0 {
		switch t := &w.creatures[i]; {
		case w.isThief(t):
			// The touch gives the lantern back. The next step kicks.
			w.takeBack(t)
			return
		case t.mood == moodDazzled:
			w.kick(t, in.dir)
		}
	}
	p.to, p.age = to, 0
	switch {
	case c.isDiggable():
		p.ticks = earthTicks
	case c == cellWeb:
		p.ticks = webTicks
	default:
		p.ticks = openTicks
	}
}

// arrive ends a step of the player.
func (w *world) arrive() {
	p := &w.player
	from, to := p.at, p.to
	p.mover = mover{at: to, to: to}
	w.isToPlayer = false
	switch w.at(to) {
	case cellEarth:
		w.set(to, cellAir)
		w.emit(event{kind: evDig, at: to, dir: p.look, points: earthPoints})
		w.addScore(earthPoints)
	case cellGold:
		w.set(to, cellAir)
		if w.goldAge > goldTrailTicks {
			w.golds = 0
		}
		w.golds, w.goldAge = w.golds+1, 0
		w.emit(event{kind: evGold, at: to, n: w.golds, points: goldPoints})
		w.addScore(goldPoints)
	case cellRelicEarth, cellRelic:
		w.set(to, cellAir)
		w.relicFound = true
		w.emit(event{kind: evRelic, at: to, points: relicPoints})
		w.addScore(relicPoints)
	case cellWeb:
		w.set(to, cellAir)
		w.emit(event{kind: evTearWeb, at: to})
	}
	// A creature that was dazzled in the cell during the step is kicked now.
	for i := range w.creatures {
		if c := &w.creatures[i]; c.mood == moodDazzled && c.at == to {
			d := dirUp
			for _, e := range allDirs {
				if from.step(e) == to {
					d = e
				}
			}
			w.kick(c, d)
		}
	}
}
