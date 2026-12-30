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

import "time"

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

// direction is where something moves. The numbers follow those of the flies.
type direction uint8

const (
	dirNone direction = iota
	dirLeft
	dirUp
	dirRight
	dirDown
)

func (d direction) isHorizontal() bool { return d == dirLeft || d == dirRight }

// step is how much the index of a cell changes in a direction.
func (d direction) step() int { return [...]int{0, -1, -mapW, 1, mapW}[d] }

// delta returns the distance to the next cell in a direction.
func (d direction) delta() (dx, dy int) {
	return [...]int{0, -1, 0, 1, 0}[d], [...]int{0, 0, -1, 0, 1}[d]
}

// action is what the player does in a tick. With a snap, the player takes the cell without moving there.
type action struct {
	dir    direction
	isSnap bool
}

// eventKind is something in the world that can be heard or seen, or changes the score.
type eventKind uint8

const (
	evStart            eventKind = iota // The time starts, and the player will be born.
	evBorn                              // The player is born.
	evStep                              // The player moved into space.
	evDig                               // The player took dirt.
	evDiamond                           // The player took a diamond. n is its value.
	evPush                              // The player pushed a boulder. The position is its new one.
	evBoulderLand                       // n is how many cells it fell.
	evDiamondLand                       // The same.
	evExitOpen                          // The position is that of the player.
	evExplosion                         // Of a firefly.
	evDiamondExplosion                  // Of a butterfly.
	evPlayerDied                        // The player explodes.
	evMagicStart                        // The magic wall is active now.
	evMagic                             // Something fell into a magic wall. n is 1 if it comes out.
	evAmoebaGrow
	evAmoebaBig      // The amoeba will turn into boulders.
	evAmoebaEnclosed // The amoeba will turn into diamonds.
	evSlime          // Something went through slime.
	evWallGrow
	evTimeout
	evWon
	numEvents
)

// event has the index of the cell where it happened.
type event struct {
	kind eventKind
	cell int
	n    int
}

// state is what the player does.
type state uint8

const (
	stateUnborn state = iota
	stateAlive
	stateWon
	stateDied
	stateTimeout
)

const (
	pushChance  = 250_000 // In a million.
	goneTicks   = 16      // The cave is over when there was no player for this long.
	eventsSpace = 1024    // So that a tick doesn't have to get memory.

	explosionCost = 1200 // Microseconds.
	animationCost = 2600
)

// world is a cave while it is played. It doesn't know anything about the screen or the clock. Its state is
// the same after the same actions, and it can be copied with clone.
type world struct {
	cave  *cave
	level int // From 0.
	cells cells
	state state
	ticks int

	// What the renderer needs to move elements smoothly. The rules don't use it.
	before cells              // The map before the last tick.
	moved  [mapSize]direction // How the element of a cell got there in the last tick.
	fallen [mapSize]uint8     // How far a falling element has come.
	doing  action             // What the player did in the last tick.
	player int                // The cell of the player, or where the player was. Before that, the inbox.

	c64  c64Rand
	rand glibRand

	collected, needed int
	diamondValue      int // Of the next diamond.
	isOpen            bool
	score             int
	hasStarted        bool
	inboxFlash        bool
	goneFor           int // Ticks since a player was seen.

	magic     magicState
	magicTime int

	amoeba       amoebaState
	amoebaTime   int
	amoebaIsFast bool
	amoebaCount  int  // In this tick.
	amoebaIsFree bool // Whether a cell could grow in this tick.

	// All times are in milliseconds of the cave: a second can have 1000 or 1200.
	second       int
	timeLeft     int
	untilStart   int
	startTicks   int // Until the start, if the cave counts ticks.
	speed        int // Length of a tick.
	cost         int // Of the last tick, in microseconds.
	animationFee int

	events []event
}

// newWorld returns the start of a cave at a level from 0 to 4. The seed is for pushing and amoeba.
func newWorld(c *cave, level int, seed uint32) *world {
	w := &world{
		cave: c, level: level,
		needed: c.diamonds[level], diamondValue: c.diamondValue[0],
		second: 1000,
		events: make([]event, 0, eventsSpace),
	}
	if c.isPAL {
		w.second = 1200
	}
	w.timeLeft = c.time[level] * w.second
	w.magicTime = c.magicTime[level] * w.second
	w.amoebaTime = c.amoebaTime[level] * w.second
	w.untilStart = c.hatchingTime[level] * w.second
	w.startTicks = c.hatchingTick[level]
	w.rand.seed(seed)
	m, rng := c.build(level)
	w.cells, w.before, w.c64 = *m, *m, rng

	var hasFirefly, hasButterfly, hasAmoeba bool
	for i, e := range w.cells {
		w.cost += infos[e].cost
		hasFirefly = hasFirefly || e.isFirefly()
		hasButterfly = hasButterfly || e.isButterfly()
		hasAmoeba = hasAmoeba || e == elAmoeba
		if e == elInbox {
			w.player = i
		}
	}
	if hasFirefly {
		w.animationFee += animationCost
	}
	if hasButterfly {
		w.animationFee += animationCost
	}
	if hasAmoeba {
		w.animationFee += 2 * animationCost
	}
	w.updateSpeed()
	return w
}

// clone returns a copy that goes on in the same way.
func (w *world) clone() *world {
	c := *w
	c.events = make([]event, 0, eventsSpace)
	return &c
}

// tick moves the world forward by one tick. The events are for sounds, effects and the score. They are
// valid until the next tick.
func (w *world) tick(in action) []event {
	w.events = w.events[:0]
	w.ticks++
	w.before = w.cells
	clear(w.moved[:])
	w.doing = in
	w.goneFor++
	w.inboxFlash = !w.inboxFlash
	w.cost, w.amoebaCount, w.amoebaIsFree = 0, 0, false

	isInboxLit := w.inboxFlash
	for i := range w.cells {
		e := w.cells[i]
		if e&scanned != 0 {
			w.cells[i] = e &^ scanned
			continue
		}
		w.cost += infos[e].cost
		switch {
		case e == elBoulder || e == elDiamond:
			w.startFall(i, e+1) // The falling one is the next element.
		case e == elBoulderFalling || e == elDiamondFalling:
			w.fall(i, e)
		case e.isFirefly():
			w.moveFly(i, elFirefly, -1)
		case e.isButterfly():
			w.moveFly(i, elButterfly, 1)
		case e == elAmoeba:
			w.growAmoeba(i)
		case e == elPlayer:
			w.goneFor = 0
			if w.state == stateUnborn {
				w.state = stateAlive
			}
			w.movePlayer(i, in)
		case e == elInbox:
			w.goneFor = 0
			if w.hasStarted && !isInboxLit {
				w.put(i, elBirth1)
			}
			isInboxLit = !isInboxLit
		case e == elBirth1 || e == elBirth2:
			w.goneFor = 0
			w.put(i, e+1)
		case e == elBirth3:
			w.goneFor = 0
			w.put(i, elPlayer)
			w.emit(evBorn, i, 0)
		case e == elExplosion5:
			w.put(i, elSpace)
		case e == elDiamondBirth5:
			w.put(i, elDiamond)
		case e.isExplosion() || e.isDiamondBirth():
			w.put(i, e+1)
		case e == elExitClosed:
			if w.isOpen {
				w.put(i, elExitOpen)
			}
		case e == elExpandingWall:
			w.expandWall(i)
		case e == elSlime:
			w.seepSlime(i)
		}
		w.cells[i] &^= scanned
	}

	w.finishScan()
	w.updateSpeed()
	w.finishAmoeba()
	w.updateTimes()
	return w.events
}

// finishScan removes all marks, starts the explosions and finds the player.
func (w *world) finishScan() {
	for i, e := range w.cells {
		e &^= scanned
		if e == elExplosion1 || e == elDiamondBirth1 {
			e++
		}
		w.cells[i] = e
		if e == elPlayer || e == elInbox || e.isBirth() {
			w.player = i
		}
	}
}

// tickTime returns how long the last tick takes.
func (w *world) tickTime() time.Duration {
	// The seconds of a PAL cave have 1200 of its milliseconds, but the length of a tick is in real ones.
	return time.Duration(w.speed) * time.Millisecond
}

func (w *world) emit(kind eventKind, cell, n int) {
	w.events = append(w.events, event{kind, wrap(cell), n})
}

// wrap returns the index of a cell that can be above or below the map. See [cells].
func wrap(i int) int {
	switch {
	case i < 0:
		return i + mapSize
	case i >= mapSize:
		return i - mapSize
	default:
		return i
	}
}

func (w *world) at(i int) element { return w.cells[wrap(i)] }

// put writes an element with the mark, if it gets one.
func (w *world) put(i int, e element) {
	i = wrap(i)
	if e.has(propMarked) {
		e |= scanned
	}
	w.cells[i] = e
	w.moved[i] = dirNone
}

// move moves an element to the next cell in a direction and leaves space.
func (w *world) move(i int, dir direction, e element) {
	w.put(i+dir.step(), e)
	w.put(i, elSpace)
	w.moved[wrap(i+dir.step())] = dir
}

// moveFalling is like move, and counts how far the element has fallen.
func (w *world) moveFalling(i int, dir direction, e element) {
	w.move(i, dir, e)
	n := w.fallen[i]
	if dir == dirDown {
		n = min(n+1, mapH)
	}
	w.fallen[wrap(i+dir.step())] = n
}

// startFall lets a boulder or diamond fall or roll if it can.
func (w *world) startFall(i int, falling element) {
	w.fallen[i] = 0
	switch {
	case w.at(i+mapW) == elSpace:
		w.moveFalling(i, dirDown, falling)
	case w.at(i + mapW).has(propRound):
		w.roll(i, falling)
	}
}

// roll moves an element to the left or right if there is space for it, also below.
func (w *world) roll(i int, e element) bool {
	for _, dir := range [...]direction{dirLeft, dirRight} {
		if w.at(i+dir.step()) == elSpace && w.at(i+dir.step()+mapW) == elSpace {
			w.moveFalling(i, dir, e)
			return true
		}
	}
	return false
}

func (w *world) fall(i int, e element) {
	below := w.at(i + mapW)
	switch {
	case below == elMagicWall:
		w.enterMagicWall(i, e)
	case below.has(propExplodes):
		w.explode(i + mapW)
	case below == elSpace:
		w.moveFalling(i, dirDown, e)
	case below.has(propRound) && w.roll(i, e):
	default:
		kind := evBoulderLand
		if e == elDiamondFalling {
			kind = evDiamondLand
		}
		w.emit(kind, i, int(w.fallen[i]))
		w.put(i, e-1)
	}
}

// explode destroys the 9 cells around a fly or a player.
func (w *world) explode(center int) {
	center = wrap(center)
	w.cost += explosionCost
	to, kind := elExplosion1, evExplosion
	switch e := w.cells[center] &^ scanned; {
	case e.isButterfly():
		to, kind = elDiamondBirth1, evDiamondExplosion
	case e == elPlayer:
		kind = evPlayerDied
	}
	w.emit(kind, center, 0)
	for dy := -mapW; dy <= mapW; dy += mapW {
		for dx := -1; dx <= 1; dx++ {
			i := center + dy + dx
			e := w.at(i)
			if e == elSteel {
				continue
			}
			if e&^scanned == elPlayer && kind != evPlayerDied {
				w.emit(evPlayerDied, i, 0)
			}
			w.put(i, to)
		}
	}
}

// magicState is the state of all magic walls.
type magicState uint8

const (
	magicDormant magicState = iota
	magicActive
	magicExpired
)

// enterMagicWall lets something fall into a magic wall. It always disappears, and comes out as something
// else if the wall is active and there is space below it.
func (w *world) enterMagicWall(i int, e element) {
	if w.magic == magicDormant {
		w.magic = magicActive
		w.emit(evMagicStart, i+mapW, 0)
	}
	out := 0
	if w.magic == magicActive && w.at(i+2*mapW) == elSpace {
		out = 1
		to := elDiamondFalling
		if e == elDiamondFalling {
			to = elBoulderFalling
		}
		w.put(i+2*mapW, to)
		w.fallen[wrap(i+2*mapW)] = 1
	}
	w.put(i, elSpace)
	w.emit(evMagic, i+mapW, out)
}

func (w *world) expandWall(i int) {
	for _, dir := range [...]direction{dirLeft, dirRight} {
		if w.at(i+dir.step()) == elSpace {
			w.put(i+dir.step(), elExpandingWall)
			w.emit(evWallGrow, i+dir.step(), 0)
			return
		}
	}
}

// seepSlime lets a boulder or a diamond through the slime now and then.
func (w *world) seepSlime(i int) {
	if w.c64.next()&w.cave.slimePermeability[w.level] != 0 || w.at(i+mapW) != elSpace {
		return
	}
	if e := w.at(i - mapW); e == elBoulder || e == elDiamond {
		w.put(i-mapW, elSpace)
		w.put(i+mapW, e+1)
		w.fallen[wrap(i+mapW)] = 1
		w.emit(evSlime, i, 0)
	}
}

// updateSpeed calculates the length of the last tick. The original game got slower when it had more to do.
func (w *world) updateSpeed() {
	delay, extra := w.cave.delay[w.level], (w.cost+w.animationFee)/1000
	switch w.cave.scheduling {
	case schedulingMS:
		w.speed = w.cave.frameTime[w.level]
	case schedulingBD1:
		base := 88
		if w.cave.isIntermission {
			base = 60
		}
		w.speed = base + extra + delay*366/100
	case schedulingBD2:
		w.speed = max(60+extra, 20*delay)
	}
}

// updateTimes subtracts the length of the tick from all times that run.
func (w *world) updateTimes() {
	if w.state == stateAlive && w.goneFor >= goneTicks {
		w.state = stateDied
	}
	if w.hasStarted {
		w.timeLeft = max(w.timeLeft-w.speed, 0)
	}
	if w.magic == magicActive {
		if w.magicTime = max(w.magicTime-w.speed, 0); w.magicTime == 0 {
			w.magic = magicExpired
		}
	}
	if w.cave.amoebaImmediately || w.amoeba == amoebaAwake {
		w.amoebaTime = max(w.amoebaTime-w.speed, 0)
		w.amoebaIsFast = w.amoebaTime == 0
	}
	if !w.hasStarted {
		w.startTicks--
		w.untilStart -= w.speed
		if w.cave.scheduling == schedulingMS && w.startTicks <= 0 || w.cave.scheduling != schedulingMS && w.untilStart <= 0 {
			w.start()
		}
	}
	if w.timeLeft == 0 && w.state != stateWon && w.state != stateTimeout {
		w.state = stateTimeout
		w.emit(evTimeout, w.player, 0)
	}
}

func (w *world) start() {
	w.hasStarted = true
	w.state = max(w.state, stateAlive)
	w.emit(evStart, w.player, 0)
	if w.needed <= 0 { // It is how many diamonds can stay in the cave.
		for _, e := range w.cells {
			if e.isDiamond() {
				w.needed++
			}
		}
		if w.needed = max(w.needed, 0); w.needed == 0 {
			w.openExit()
		}
	}
}

func (w *world) openExit() {
	w.isOpen = true
	w.diamondValue = w.cave.diamondValue[1]
	w.emit(evExitOpen, w.player, 0)
}

// secondsLeft returns the time that is left. A part of a second counts as a whole one.
func (w *world) secondsLeft() int { return (w.timeLeft + w.second - 1) / w.second }

// timeBonus returns the points for the time that is left.
func (w *world) timeBonus() int { return w.secondsLeft() * w.cave.timeValue[w.level] }
