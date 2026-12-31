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

const (
	startLives  = 3
	maxLives    = 9
	pointsALife = 500
	fastSeconds = 60 // Above this, the time that is left is counted in larger steps.
	fastStep    = 9
)

// round is the state of a game from its first to its last cave: which cave is next, the score and the lives.
type round struct {
	set   *caveSet
	cave  int // Index in set.
	level int // From 0. After the last level, the game is won.
	score int
	lives int

	// What the current cave has added in all tries, see skip.
	cavePoints, caveLives int
}

func newRound(set *caveSet, cave, level int) round {
	return round{set: set, cave: cave, level: level, lives: startLives}
}

func (r *round) current() *cave { return r.set.caves[r.cave] }

// add adds points. The player gets a new life at every 500 points.
func (r *round) add(points int) {
	before := r.score / pointsALife
	r.score += points
	r.cavePoints += points
	lives := r.lives
	r.addLives(r.score/pointsALife - before)
	r.caveLives += r.lives - lives
}

func (r *round) addLives(n int) { r.lives = min(r.lives+n, maxLives) }

// fail goes on after the player didn't get to the exit. It takes a life, and the cave has to be played again.
// An intermission costs no life, but there is only one try.
func (r *round) fail() {
	if r.current().isIntermission {
		r.next()
		return
	}
	r.lives--
}

// next goes to the next cave, and after the last one to the first one of the next level.
func (r *round) next() {
	r.cavePoints, r.caveLives = 0, 0
	r.cave++
	if r.cave == len(r.set.caves) {
		r.cave = 0
		r.level++
	}
	if !r.isWon() && r.current().isIntermission {
		r.addLives(1)
	}
}

// skip goes to the next cave without the points of the current one. The lives for these points are lost too,
// but not the last life.
func (r *round) skip() {
	r.score -= r.cavePoints
	r.lives = max(r.lives-r.caveLives, 1)
	r.next()
}

func (r *round) isWon() bool  { return r.level == numLevels }
func (r *round) isLost() bool { return r.lives == 0 }
func (r *round) isOver() bool { return r.isWon() || r.isLost() }

// bonusStep returns how many of the seconds that are left at the end of a cave are counted in one step.
func bonusStep(seconds int) int {
	if seconds > fastSeconds {
		return fastStep
	}
	return min(seconds, 1)
}

// label returns the short name of a cave: a letter, or "i" and a number for an intermission. After 26 caves
// the letters are followed by numbers.
func (set *caveSet) label(i int) string {
	n := 0
	for _, c := range set.caves[:i] {
		if c.isIntermission == set.caves[i].isIntermission {
			n++
		}
	}
	switch {
	case set.caves[i].isIntermission:
		return "i" + strconv.Itoa(n+1)
	case n < 26:
		return string(rune('A' + n))
	default:
		return strconv.Itoa(n + 1)
	}
}

// starts returns the indexes of the caves in which a game can start. These are all but the intermissions.
func (set *caveSet) starts() []int {
	var starts []int
	for i, c := range set.caves {
		if !c.isIntermission {
			starts = append(starts, i)
		}
	}
	if len(starts) == 0 { // A file that only has intermissions.
		starts = append(starts, 0)
	}
	return starts
}

// find returns the index of a cave with a label, or an error if a game can't start there. Without a label it
// is the first one.
func (set *caveSet) find(label string) (int, error) {
	starts := set.starts()
	for _, i := range starts {
		if label == "" || strings.EqualFold(set.label(i), label) {
			return i, nil
		}
	}
	return 0, fmt.Errorf("no cave %q in %s, the first is %s and the last is %s",
		label, set.name, set.label(starts[0]), set.label(starts[len(starts)-1]))
}
