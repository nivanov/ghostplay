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

// form is the size and the ability of the player.
type form uint8

const (
	formSmall form = iota
	formBig
	formTinder // Big, and throws sparks.
)

// playerState is what the player keeps between levels and lives.
type playerState struct {
	lives, points, chimes int
	form                  form
	halfway               bool // The halfway point of the current level was reached.
}

// newPlayerState returns the state at the start of a game.
func newPlayerState() playerState { return playerState{lives: startLives} }

// addPoints adds points and shows them at a place in subs.
func (w *world) addPoints(n, x, y int) {
	w.ps.points = min(w.ps.points+n, maxPoints)
	w.emit(evPoints, x, y, n, 0)
}

// addLife gives a life.
func (w *world) addLife(x, y int) {
	w.ps.lives = min(w.ps.lives+1, maxLives)
	w.emit(evLife, x, y, 0, 0)
}

// addSeries gives the points of the step i of a series, or a life after the
// last step.
func (w *world) addSeries(i, x, y int) {
	if i >= len(seriesPoints) {
		w.addLife(x, y)
		return
	}
	w.addPoints(seriesPoints[i], x, y)
}

// addChime counts a chime: 200 points, and a life for each 100.
func (w *world) addChime(x, y int) {
	if w.chimeChain.ticks > 0 {
		w.chimeChain.n++
	} else {
		w.chimeChain.n = 0
	}
	w.chimeChain.ticks = chimeSeriesTicks
	w.emit(evChime, x, y, w.chimeChain.n, 0)
	w.addPoints(chimePoints, x, y)
	w.ps.chimes++
	if w.ps.chimes >= chimesForLife {
		w.ps.chimes -= chimesForLife
		w.addLife(x, y)
	}
}
