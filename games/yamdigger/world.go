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

import "math/rand/v2"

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

// state is whether a level is still played.
type state uint8

const (
	statePlaying state = iota
	stateWon
	stateDied
)

// action is what the player does in a tick.
type action uint8

const (
	actNone action = iota // Go on.
	actLeft
	actRight
	actUp
	actDown
	actStop
	numActions
)

// eventKind is what happened in a tick.
type eventKind uint8

const (
	evFall      eventKind = iota // The player starts to fall.
	evLand                       // The player stops falling.
	evYam                        // The player took a yam.
	evDoorOpen                   // All yams are gone.
	evLevelDone                  // The player went through the door.
)

// event is something that happened in a tick, for sounds, effects and the score. The position is a
// cell. For the player, the guards and the door it is the left one of the two cells.
type event struct {
	kind eventKind
	x, y int8
}

// points returns the points that the player gets for the event.
func (e event) points() int {
	switch e.kind {
	case evYam:
		return 250
	case evLevelDone:
		return 1500
	default:
		return 0
	}
}

// world is a level that is being played. It changes only in tick, and only depending on the level, the
// seed and the actions. It has no pointers except in events, so that it can be copied.
type world struct {
	cells    cellMap
	ticks    int // Ticks since the start.
	state    state
	rnd      uint64 // State of the random numbers.
	yamsLeft int    // Yams in the map and those that the guards have.
	doorX    int    // Column of the left half of the door, which is in row 0.
	doorOpen bool
	player   player

	events   []event   // Events of the current tick.
	eventBuf [16]event // For events, so that a tick doesn't allocate.
}

// newWorld returns the start of a level. rng picks the yam counters.
func newWorld(l *level, rng *rand.Rand) *world {
	return &world{
		cells:    l.cells,
		rnd:      rng.Uint64(),
		yamsLeft: l.yams,
		doorX:    l.doorX,
		player:   player{actor: newActor(playerStartX, playerStartY)},
	}
}

// clone returns a copy with the same random numbers. It has no events.
func (w *world) clone() *world {
	c := *w
	c.events = nil
	return &c
}

// tick moves the world forward by one tick. The events are for sounds, effects and the score. They are
// valid until the next tick. Nothing happens anymore after the player has won or died.
func (w *world) tick(in action) []event {
	if w.state != statePlaying {
		return nil
	}
	w.ticks++
	w.events = w.eventBuf[:0]
	w.movePlayer(in)
	w.takeYams()
	w.checkDoor()
	return w.events
}

func (w *world) addEvent(kind eventKind, x, y int) {
	w.events = append(w.events, event{kind: kind, x: int8(x), y: int8(y)})
}

// takeYams takes the yams from the cells of the player.
func (w *world) takeYams() {
	x, y := w.player.x(), w.player.y()
	for i := x; i <= x+1; i++ {
		if w.cells[i][y] == cellYam {
			w.cells[i][y] = cellEmpty
			w.yamsLeft--
			w.addEvent(evYam, i, y)
		}
	}
}

// checkDoor opens the door when all yams are gone, and completes the level when the player is in it.
func (w *world) checkDoor() {
	if !w.doorOpen && w.yamsLeft == 0 {
		w.doorOpen = true
		w.addEvent(evDoorOpen, w.doorX, 0)
	}
	p := &w.player
	if w.doorOpen && p.isAligned() && p.y() == 0 && p.x() == w.doorX {
		w.state = stateWon
		w.addEvent(evLevelDone, w.doorX, 0)
	}
}

const (
	startLives = 5
	maxLives   = 100
)

// round is what stays when a level restarts.
type round struct {
	level int // Index of the current level.
	lives int
	score int
}

func newRound(level int) round { return round{level: level, lives: startLives} }

// add adds the points and lives for the events of a tick.
func (r *round) add(events []event) {
	for _, e := range events {
		r.score += e.points()
		if e.kind == evLevelDone {
			r.level++
			r.lives = min(r.lives+1, maxLives)
		}
	}
}

// loseLife is for a death and for giving up. It returns false if this was the last life.
func (r *round) loseLife() bool {
	r.lives--
	return r.lives > 0
}
