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

// This file has the types that the simulation shares with the bot and the drawing. The simulation doesn't
// import the engine.

const (
	roundW         = 30 // Columns of a round.
	roundH         = 20 // Rows of a round.
	ticksPerSecond = 15
	numRounds      = 24
)

// pos is a cell of a round.
type pos struct{ x, y int }

func (p pos) step(d dir) pos {
	v := dirSteps[d]
	return pos{p.x + v.x, p.y + v.y}
}

// dir is a direction. The order is the one for ties between shortest ways.
type dir uint8

const (
	dirNone dir = iota
	dirUp
	dirLeft
	dirDown
	dirRight
)

var (
	allDirs  = [...]dir{dirUp, dirLeft, dirDown, dirRight}
	dirSteps = [...]pos{dirUp: {0, -1}, dirLeft: {-1, 0}, dirDown: {0, 1}, dirRight: {1, 0}}
)

func (d dir) back() dir {
	return [...]dir{dirUp: dirDown, dirLeft: dirRight, dirDown: dirUp, dirRight: dirLeft}[d]
}

// cell is what is in a cell of a round. The player, creatures, the lantern and fire are not cells.
type cell uint8

const (
	cellAir cell = iota
	cellEarth
	cellGold       // In earth.
	cellRelicEarth // The relic in earth.
	cellRelic      // The relic after a fire has burned the earth around it. It is open.
	cellRock
	cellGas
	cellWeb
	cellSlab
	cellProp
)

// isOpen reports whether creatures, slides and the lantern can go through the cell.
func (c cell) isOpen() bool {
	return c == cellAir || c == cellGas || c == cellWeb || c == cellRelic
}

// isDiggable reports whether the player has to dig to enter the cell.
func (c cell) isDiggable() bool { return c == cellEarth || c == cellGold || c == cellRelicEarth }

// action is what the player wants to do in a tick. The world ignores it while the player can't act, see
// [world.canAct]. A direction with a throw turns the player first.
type action struct {
	dir     dir
	isThrow bool
	giveUp  bool // Lose a life. Works at any time.
}

// mover is a thing that goes from cell to cell. It is in the cell at until the step is over, and then in the
// cell to. Without a step, both are the same.
type mover struct {
	at, to pos
	age    int // Ticks of the step that are over.
	ticks  int // Ticks that the step takes, or 0 without a step.
}

// offset returns how far the thing is on its way from at to to, from 0 to 1, for the drawing. part is the
// part of the current tick that is over.
func (m mover) offset(part float32) float32 {
	if m.ticks == 0 {
		return 0
	}
	return min(1, (float32(m.age)+part)/float32(m.ticks))
}

type player struct {
	mover
	start pos
	look  dir
	safe  int // Ticks for which nothing can kill the player.
}

type kind uint8

const (
	kindSnuffler kind = iota
	kindBurr
	kindWeaver
	kindFilch
)

type mood uint8

const (
	moodAwake   mood = iota
	moodDazzled      // Stands still, see creature.dazzle.
	moodSliding      // Part of a slide. The slide has the place.
	moodDead
)

type creature struct {
	mover
	id      int // The index in world.creatures. It never changes.
	kind    kind
	mood    mood
	start   pos
	look    dir
	dazzle  int  // Ticks until it is awake again.
	gnaws   bool // A Snuffler that gnaws through earth at the moment.
	waits   int  // Ticks without a way to the player.
	strolls int  // Steps of a Weaver since its last web.
}

type lanternState uint8

const (
	lanternHeld  lanternState = iota // The player has it.
	lanternFlies                     // On its way out.
	lanternReturns
	lanternTaken // A Filch has it.
)

type lantern struct {
	state lanternState
	at    pos
	prev  pos // The cell of the tick before, for the drawing.
	dir   dir
	cells int // Cells of the flight so far.
	thief int // The ID of the Filch that has it.
	held  int // Ticks that the Filch has had it.
}

// slide is a kicked creature on its way, with those that it takes along.
type slide struct {
	at, prev pos
	dir      dir
	riders   []int // IDs of creatures. The first one was kicked.
	kick     int   // The number of the kick, for the points.
}

type slabState uint8

const (
	slabRests slabState = iota
	slabShakes
	slabFalls
)

// slab is one block of connected slab cells. They are in world.cells too.
type slab struct {
	cells []pos
	props []pos // Those that are still there.
	state slabState
	age   int // Ticks in the state.
	kick  int // The number of the kick that has dropped it, or 0.
}

type phase uint8

const (
	phasePlays phase = iota
	phaseDead        // A life was lost. The next tick puts the player and the creatures at their starts.
	phaseLost        // The last life was lost. Ticks do nothing.
	phaseWon         // No creature is left. Ticks do nothing.
)

// event is something that happened in a tick, for the sounds and effects.
type event struct {
	kind   eventKind
	at     pos
	dir    dir
	id     int // The creature, if there is one.
	n      int // A number, see the kinds.
	points int // Points that were given for it.
}

type eventKind uint8

const (
	evDig        eventKind = iota // A cell of earth was dug.
	evGold                        // n is the number of the gold within the trail, starting with 1.
	evRelic                       // The relic was found.
	evTearWeb                     // The player went into a web.
	evThrow                       // The lantern was thrown.
	evTurn                        // The lantern turned. dir is the new direction.
	evReturn                      // The lantern starts to come back.
	evCatch                       // The player has the lantern again.
	evDazzle                      // A creature was dazzled.
	evWake                        // A dazzled creature is awake again.
	evKick                        // The player kicked a creature.
	evTake                        // A slide took a creature along. n is the number of its creatures now.
	evBurst                       // The creatures of a slide burst. n is their number.
	evBurnWeb                     // The lantern, a slide or fire burned a web.
	evWeave                       // A Weaver made a web.
	evIgnite                      // Gas was lit from outside.
	evFire                        // A cell began to burn.
	evScorch                      // Fire destroyed earth.
	evKill                        // Fire or a slab killed a creature. n is the number of the chain so far.
	evScore                       // The points of a chain are final. n is its number of creatures.
	evPropBreaks                  //
	evSlabShakes                  // at is the middle of the block.
	evSlabFalls                   // The block starts to fall.
	evSlabLands                   // n is the number of its cells.
	evGnaw                        // A Snuffler begins to gnaw a cell. at is this cell.
	evGnawed                      // The cell is open now.
	evSteal                       // A Filch took the lantern.
	evDrop                        // A Filch lost the lantern.
	evAnger                       // n is 1 for the faster steps, 2 for the gnawing without a wait.
	evExtraLife                   //
	evDeath                       // The player died.
	evRestart                     // The player and the creatures are at their starts again.
	evWon                         // points is the bonus for the time.
)

// round is a parsed or generated round.
type round struct {
	name, hint string
	number     int // 1 to 24, or the depth of an endless round.
	isEndless  bool
	region     int // 1 to 4.
	cells      [roundH][roundW]cell
	start      pos
	creatures  []creatureStart // In the order of the file.
	angerSecs  int             // The time to the anger, 45 in made rounds.
}

type creatureStart struct {
	at   pos
	kind kind
}
