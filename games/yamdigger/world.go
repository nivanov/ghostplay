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
	actShootLeft
	actShootRight
	numActions
)

// eventKind is what happened in a tick.
type eventKind uint8

const (
	evFall        eventKind = iota // The player starts to fall.
	evLand                         // The player stops falling.
	evShot                         // A bullet appears.
	evBrickHit                     // A bullet made a hole.
	evHoleClosed                   // The hole is a brick again.
	evYam                          // The player took a yam.
	evGuardYam                     // A guard took a yam.
	evGuardDrop                    // A guard dropped its yam.
	evGuardKilled                  // By a hole or by lava.
	evDoorOpen                     // Enough yams are gone.
	evLevelDone                    // The player went through the door.
	evPlayerDied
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
	case evGuardKilled:
		return 75
	case evLevelDone:
		return 1500
	default:
		return 0
	}
}

const (
	holeTicks    = 360 // How long a hole is open.
	closingTicks = 36  // For this long at the end it is drawn as closing.
	maxHoles     = 512 // More than one for each tick of holeTicks and of the longest flight of a bullet.
	bulletTicks  = 2   // Time for a cell.
	maxBullets   = 100 // More than the ticks of the longest flight. There is at most one shot in a tick.
	lavaTicks    = 4   // Time between two moves of the lava.
)

// hole is a brick that was shot. Its cell is cellHole. If lava flows into it, it isn't a hole anymore,
// and the brick doesn't come back.
type hole struct {
	x, y uint8
	left uint16 // Ticks until it closes. At the end of the tick of the hit it is holeTicks.
}

// age returns the ticks since the hit.
func (h hole) age() int { return holeTicks - int(h.left) }

// closing returns how many of the last closingTicks of the hole have passed, or false if it isn't
// closing yet.
func (h hole) closing() (int, bool) { return closingTicks - int(h.left), h.left <= closingTicks }

// bullet flies through everything except walls.
type bullet struct {
	x, y int
	dir  direction // dirLeft or dirRight, or dirNone if this bullet isn't used.
	wait int       // Ticks until the next move.
}

// place is a cell. The zero value is in the border, where nothing can be.
type place struct{ x, y uint8 }

// world is a level that is being played. It changes only in tick, and only depending on the level, the
// seed and the actions. It has no pointers except in events, so that it can be copied.
type world struct {
	cells    cellMap
	ticks    int // Ticks since the start.
	state    state
	rnd      uint64 // State of the random numbers.
	yams     int    // Yams in the level at its start.
	yamsLeft int    // Yams in the map and those that the guards have.
	doorX    int    // Column of the left half of the door, which is in row 0.
	doorOpen bool
	player   player
	guards   [len(guardStartX)]guard
	bullets  [maxBullets]bullet
	holes    [maxHoles]hole
	numHoles int

	// For a yam that a guard has dropped, its place at the start of the level. All others are zero.
	yamHomes [mapW][mapH]place

	events   []event   // Events of the current tick.
	eventBuf [16]event // For events, so that a tick doesn't allocate.
}

// newWorld returns the start of a level. rng picks the yam counters.
func newWorld(l *level, rng *rand.Rand) *world {
	w := &world{
		cells:    l.cells,
		rnd:      rng.Uint64(),
		yams:     l.yams,
		yamsLeft: l.yams,
		doorX:    l.doorX,
		player:   player{actor: newActor(playerStartX, playerStartY)},
	}
	for i, x := range guardStartX {
		w.guards[i] = newGuard(x)
	}
	return w
}

// restart returns the start of the level l after a death in w. The yams that are gone stay gone, and
// those that a guard has moved are back in their places.
func (w *world) restart(l *level, rng *rand.Rand) *world {
	var isLeft [mapW][mapH]bool
	for x := range w.cells {
		for y, c := range w.cells[x] {
			if c == cellYam {
				home := w.yamHome(x, y)
				isLeft[home.x][home.y] = true
			}
		}
	}
	for i := range w.guards {
		if g := &w.guards[i]; g.hasYam {
			isLeft[g.yamHome.x][g.yamHome.y] = true
		}
	}
	next := newWorld(l, rng)
	for x := range next.cells {
		for y, c := range next.cells[x] {
			if c == cellYam && !isLeft[x][y] {
				next.cells[x][y] = cellEmpty
				next.yamsLeft--
			}
		}
	}
	return next
}

// yamHome returns where the yam in the cell was at the start of the level.
func (w *world) yamHome(x, y int) place {
	if home := w.yamHomes[x][y]; home != (place{}) {
		return home
	}
	return place{uint8(x), uint8(y)}
}

// removeYam takes a yam out of the map.
func (w *world) removeYam(x, y int) {
	w.cells[x][y] = cellEmpty
	w.yamHomes[x][y] = place{}
}

// yamsForDoor returns how many yams have to be gone before the door opens: 75%, rounded up.
func (w *world) yamsForDoor() int { return w.yams - w.yams/4 }

// yamsGone returns how many yams were taken by the player or lost by a guard.
func (w *world) yamsGone() int { return w.yams - w.yamsLeft }

// randInt returns a random number from 0 to n-1. The state is in the world, so that a clone continues
// with the same numbers. This is the SplitMix64 generator.
func (w *world) randInt(n int) int {
	w.rnd += 0x9e3779b97f4a7c15
	z := w.rnd
	z = (z ^ z>>30) * 0xbf58476d1ce4e5b9
	z = (z ^ z>>27) * 0x94d049bb133111eb
	z ^= z >> 31
	return int(z % uint64(n))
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
	if w.state == stateWon {
		return w.events
	}
	w.moveBullets()
	w.moveGuards()
	if w.ticks%lavaTicks == 0 {
		w.moveLava()
	}
	isCrushed := w.updateHoles()
	w.updateGuards()
	if p := &w.player; isCrushed || w.isInLava(&p.actor) || w.isCaught() {
		w.state = stateDied
		w.addEvent(evPlayerDied, p.x(), p.y())
	}
	return w.events
}

// openHoles returns the holes in no special order.
func (w *world) openHoles() []hole { return w.holes[:w.numHoles] }

func (w *world) addEvent(kind eventKind, x, y int) {
	w.events = append(w.events, event{kind: kind, x: int8(x), y: int8(y)})
}

// takeYams takes the yams from the cells of the player.
func (w *world) takeYams() {
	x, y := w.player.x(), w.player.y()
	for i := x; i <= x+1; i++ {
		if w.cells[i][y] == cellYam {
			w.removeYam(i, y)
			w.yamsLeft--
			w.addEvent(evYam, i, y)
		}
	}
}

// checkDoor opens the door when enough yams are gone, and completes the level when the player is in it.
func (w *world) checkDoor() {
	if !w.doorOpen && w.yamsGone() >= w.yamsForDoor() {
		w.doorOpen = true
		w.addEvent(evDoorOpen, w.doorX, 0)
	}
	p := &w.player
	if w.doorOpen && p.isAligned() && p.y() == 0 && p.x() == w.doorX {
		w.state = stateWon
		w.addEvent(evLevelDone, w.doorX, 0)
	}
}

// moveBullets moves all bullets.
func (w *world) moveBullets() {
	for i := range w.bullets {
		if b := &w.bullets[i]; b.dir != dirNone {
			w.moveBullet(b)
		}
	}
}

// moveBullet moves the bullet by one cell when it is time. It ends at a wall, and a brick becomes a
// hole.
func (w *world) moveBullet(b *bullet) {
	if b.wait--; b.wait > 0 {
		return
	}
	b.wait = bulletTicks
	dx, _ := b.dir.delta()
	b.x += dx
	c := &w.cells[b.x][b.y]
	if !c.is(isWall) {
		return
	}
	if *c == cellBrick {
		*c = cellHole
		w.holes[w.numHoles] = hole{x: uint8(b.x), y: uint8(b.y), left: holeTicks + 1}
		w.numHoles++
		w.addEvent(evBrickHit, b.x, b.y)
	}
	*b = bullet{}
}

// updateHoles closes the holes whose time is over, and kills the guards in them. It reports whether one
// of them has crushed the player.
func (w *world) updateHoles() (isCrushed bool) {
	for i := 0; i < w.numHoles; {
		h := &w.holes[i]
		if h.left--; h.left > 0 {
			i++
			continue
		}
		x, y := int(h.x), int(h.y)
		w.removeHole(i)
		w.cells[x][y] = cellBrick
		w.addEvent(evHoleClosed, x, y)
		if w.player.touches(x, y) {
			isCrushed = true
		}
		for j := range w.guards {
			if g := &w.guards[j]; g.reborn == 0 && g.touches(x, y) {
				w.killGuard(g)
			}
		}
	}
	return isCrushed
}

func (w *world) removeHole(i int) {
	w.numHoles--
	w.holes[i] = w.holes[w.numHoles]
	w.holes[w.numHoles] = hole{}
}

const (
	startLives = 5
	maxLives   = 100
	skipCost   = 1500 // Points for skipping a level, on top of the points from the level.
)

// round is what stays when a level restarts.
type round struct {
	level int // Index of the current level.
	lives int
	score int

	levelScore int // The score when the player first got to the level. A restart doesn't change it.
}

func newRound(level int) round { return round{level: level, lives: startLives} }

// add adds the points and lives for the events of a tick.
func (r *round) add(events []event) {
	for _, e := range events {
		r.score += e.points()
		if e.kind == evLevelDone {
			r.level++
			r.lives = min(r.lives+1, maxLives)
			r.levelScore = r.score
		}
	}
}

// skipLevel goes to the next level without a new life. The player loses all points from this level, also
// those from before a restart, and skipCost. The score is never below 0.
func (r *round) skipLevel() {
	r.level++
	r.score = max(r.levelScore-skipCost, 0)
	r.levelScore = r.score
}

// loseLife is for a death and for giving up. It returns false if this was the last life.
func (r *round) loseLife() bool {
	r.lives--
	return r.lives > 0
}
