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

import "slices"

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

// movePlayer moves the player, or takes the next cell if the action is a snap.
func (w *world) movePlayer(i int, in action) {
	if in.dir == dirNone {
		return
	}
	next := i + in.dir.step()
	target := w.at(next)
	switch target {
	case elBoulder:
		if !w.push(next, in.dir) {
			return
		}
	case elSpace:
		if !in.isSnap {
			w.emit(evStep, next, 0)
		}
	case elDirt:
		w.emit(evDig, next, 0)
	case elDiamond:
		w.takeDiamond(next)
	case elExitOpen:
		w.state = stateWon
		w.emit(evWon, next, 0)
	default:
		return
	}
	if in.isSnap {
		w.put(next, elSpace)
	} else {
		w.move(i, in.dir, elPlayer)
	}
}

// push tries to push the boulder in cell i. It doesn't work each time.
func (w *world) push(i int, dir direction) bool {
	to := i + dir.step()
	if !dir.isHorizontal() || w.at(to) != elSpace || !w.rand.chance(pushChance) {
		return false
	}
	w.put(to, elBoulder)
	w.moved[wrap(to)] = dir
	w.fallen[wrap(to)] = 0
	w.emit(evPush, to, 0)
	return true
}

func (w *world) takeDiamond(i int) {
	w.score += w.diamondValue
	w.collected++
	w.emit(evDiamond, i, w.diamondValue)
	if w.collected == w.needed {
		w.openExit()
	}
}

// hasPushed reports whether the player pushed a boulder in the last tick.
func (w *world) hasPushed() bool {
	return slices.ContainsFunc(w.events, func(e event) bool { return e.kind == evPush })
}

// giveUp lets the player explode, if there is one.
func (w *world) giveUp() []event {
	w.events = w.events[:0]
	if w.state == stateAlive && w.cells[w.player] == elPlayer {
		w.explode(w.player)
		w.finishScan()
	}
	return w.events
}

// hasPlayer reports whether the player is on the map.
func (w *world) hasPlayer() bool { return w.cells[w.player] == elPlayer }

// isPlayerGone reports whether the player was born and isn't on the map anymore.
func (w *world) isPlayerGone() bool {
	e := w.cells[w.player]
	return w.state >= stateAlive && e != elPlayer && e != elInbox && !e.isBirth()
}
