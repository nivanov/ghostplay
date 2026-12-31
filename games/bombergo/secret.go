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

// secretState is what the player has done for the secret item of the stage.
type secretState struct {
	cell    int // Where the item is.
	left    int // Ticks for which it stays.
	isDone  bool
	kills   int
	bricks  int // Normal bricks that were destroyed.
	bombs   int // Bombs that exploded without the Detonator key.
	walk    int // Ticks without a stop.
	hasExit bool
	corners [4]bool

	exitHits int
}

func (s *secretState) countBomb() { s.bombs++ }

func (s *secretState) countKill() {
	s.kills++
	s.corners = [4]bool{}
}

// trackWalk counts the ticks in which the player has a direction.
func (w *world) trackWalk(d direction) {
	if d == dirNone {
		w.secret.walk = 0
	} else {
		w.secret.walk++
	}
}

// tickSecret lets the secret item appear when its condition is met, and gives it to the player.
func (w *world) tickSecret() {
	s := &w.secret
	if w.kind != kindStage || s.isDone && s.left == 0 || w.isDying() {
		return
	}
	if s.left > 0 {
		if w.cellOf(w.player.place) == s.cell {
			s.left = 0
			points := secretPoints[secretOf(w.stage)]
			w.points += points
			w.emit(event{kind: evSecretTaken, cell: s.cell, n: points})
		} else if s.left--; s.left == 0 {
			w.emit(event{kind: evSecretGone, cell: s.cell})
		}
		return
	}
	if w.isOnExit() {
		s.hasExit, s.walk = true, 0
	}
	w.trackCorners()
	if w.isSecretFound() {
		s.isDone, s.left, s.cell = true, secretTicks, w.freeCell(&w.dice, 1)
		w.emit(event{kind: evSecret, cell: s.cell, n: int(secretOf(w.stage))})
	}
}

// trackCorners remembers which corners the player has visited without leaving the outermost ring.
func (w *world) trackCorners() {
	x, y := w.player.x, w.player.y
	isLeft, isRight, isTop, isBottom := x == 1, x == w.w-2, y == 1, y == w.h-2
	c := &w.secret.corners
	switch {
	case !isLeft && !isRight && !isTop && !isBottom:
		*c = [4]bool{}
	case isLeft && isTop:
		c[0] = true
	case isRight && isTop:
		c[1] = true
	case isLeft && isBottom:
		c[2] = true
	case isRight && isBottom:
		c[3] = true
	}
}

func (w *world) isSecretFound() bool {
	s := &w.secret
	switch secretOf(w.stage) {
	case secretTarget:
		return s.hasExit && s.kills == 0
	case secretMask:
		return w.numLiving() == 0 && s.corners == [4]bool{true, true, true, true}
	case secretFounder:
		return w.numLiving() == 0 && s.bricks == 0
	case secretConsole:
		return s.bombs >= numSecretBombs
	case secretSoda:
		return s.hasExit && s.walk >= walkTicks
	case secretWrecker:
		return s.kills == 0 && s.bricks >= numBricks(w.stage) && s.exitHits == numExitHits
	default:
		return false
	}
}
