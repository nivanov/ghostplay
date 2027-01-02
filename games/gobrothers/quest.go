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
	"strconv"
	"strings"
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

// The order of the game: 8 worlds of 4 levels, and what is kept between them.

const (
	numWorlds = 8
	numLevels = 4 // In each world.
)

// stage is a place in the order of levels. World and number count from 1.
type stage struct{ world, number int }

func (s stage) id() string { return strconv.Itoa(s.world) + "-" + strconv.Itoa(s.number) }

// parseStage reads an id such as "3-2".
func parseStage(id string) (stage, error) {
	var s stage
	w, n, ok := strings.Cut(id, "-")
	if ok {
		s.world, _ = strconv.Atoi(w)
		s.number, _ = strconv.Atoi(n)
	}
	if s.world < 1 || s.world > numWorlds || s.number < 1 || s.number > numLevels || s.id() != id {
		return stage{}, fmt.Errorf("bad level %q, want 1-1 to %d-%d", id, numWorlds, numLevels)
	}
	return s, nil
}

// after returns the level after s. It is false after the last one.
func (s stage) after() (stage, bool) {
	if s.number < numLevels {
		return stage{s.world, s.number + 1}, true
	}
	if s.world < numWorlds {
		return stage{s.world + 1, 1}, true
	}
	return s, false
}

// seek returns the first level from s on that exists.
func seek(s stage, exists func(stage) bool) (stage, bool) {
	for ok := true; ok; s, ok = s.after() {
		if exists(s) {
			return s, true
		}
	}
	return stage{}, false
}

// levelExists reports whether there is a level file for a stage.
func levelExists(s stage) bool {
	f, err := levelFiles.Open("levels/" + s.id() + ".txt")
	if err != nil {
		return false
	}
	f.Close()
	return true
}

// campaign is a game: where it is and what the player has.
type campaign struct {
	quest int // 1 or 2.
	at    stage
	ps    playerState
}

// newCampaign starts a game at a level, or at the next one that exists.
func newCampaign(quest int, at stage, exists func(stage) bool) (*campaign, bool) {
	at, ok := seek(at, exists)
	if !ok {
		return nil, false
	}
	return &campaign{quest: quest, at: at, ps: newPlayerState()}, true
}

// advance goes to the next level after a win. It is false after the last one:
// then the game is won.
func (c *campaign) advance(exists func(stage) bool) bool {
	c.ps.halfway = false
	next, ok := c.at.after()
	if ok {
		next, ok = seek(next, exists)
	}
	if ok {
		c.at = next
	}
	return ok
}

// warp goes to the first level of a world. It is false if there is none from
// there on.
func (c *campaign) warp(world int, exists func(stage) bool) bool {
	c.ps.halfway = false
	next, ok := seek(stage{min(max(world, 1), numWorlds), 1}, exists)
	if ok {
		c.at = next
	}
	return ok
}

// over reports whether the last life is lost.
func (c *campaign) over() bool { return c.ps.lives <= 0 }

// continueGame starts again at the first level of the world, with 3 lives and
// 0 points.
func (c *campaign) continueGame(exists func(stage) bool) {
	c.ps = newPlayerState()
	if at, ok := seek(stage{c.at.world, 1}, exists); ok {
		c.at = at
	}
}
