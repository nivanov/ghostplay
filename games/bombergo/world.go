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

// state is whether a world still goes on.
type state uint8

const (
	statePlaying state = iota
	stateWon
	stateDied
)

// worldKind is what kind of arena a world is.
type worldKind uint8

const (
	kindStage worldKind = iota
	kindBonus
	kindBoss
)

// eventKind is something that happened in a tick, for the sounds and effects.
type eventKind uint8

const (
	evStep        eventKind = iota // The player has walked half a tile.
	evBomb                         // The player has placed a bomb.
	evExplosion                    // n is the range.
	evBrick                        // A brick starts to burn. dir is where the flame came from.
	evBrickGone                    // It has burned down.
	evExitFound                    //
	evExitHit                      // A flame hit the open exit, and enemies came out.
	evPowerFound                   // n is the power.
	evPowerHit                     // A flame hit a power-up. n is the power.
	evPowerTaken                   // n is the power.
	evKill                         // typ is the type and n the points.
	evAllDead                      // The last enemy is dead.
	evPlayerDied                   // The player dies. The state changes later.
	evTimeShort                    // Less than 30 units of time are left.
	evTimeOver                     //
	evEnemy                        // An enemy came later than the others. typ is its type.
	evSecret                       // The secret item has appeared. n is its number.
	evSecretTaken                  // n are the points.
	evSecretGone                   //
	evMysteryEnds                  //
	evDetonator                    //
	evWon                          //
	evKick                         // From here on only in the Normal mode.
	evBombStops                    // A sliding bomb stops.
	evThrow                        //
	evNoThrow                      // A throw isn't possible.
	evLand                         // A thrown bomb lands or bounces.
	evStun                         // It landed on an enemy. typ is its type.
	evFire                         // Grass starts to burn.
	evBelt                         // The player steps on a belt.
	evIce                          // The player slides further than they wanted.
	evPortal                       // Something goes through a portal. n is the cell where it comes out.
	evCrack                        // A cracked tile starts to break.
	evHole                         // It breaks.
	evHoleClosed                   //
	evChain                        // A chain grows. n is the number of bombs, and typ the level from 0 to 4.
	evChainEnd                     // n are the points.
	evBossWarns                    // n is the attack from 1 to 4.
	evBossAttacks                  // n is the attack.
	evBossHit                      // n is the health that is left.
	evBossJumps                    // The boss is at its new place.
	evBossFlash                    // It will jump to this place soon.
	evBossDead                     // n are the points.
	evSlag                         // A lump of slag lands.
	evBeltsTurn                    //
	numEventKinds
)

// event is something that happened at a tile.
type event struct {
	kind eventKind
	cell int
	n    int
	typ  enemyType
	dir  direction
}

// move is what the player does in a tick.
type move struct {
	dir      direction
	look     direction // Where the player looks if they don't move.
	bomb     bool
	detonate bool
	throw    bool
}

// player is the figure of the player.
type player struct {
	place
	dir      direction // Where they look.
	isMoving bool      // Whether they moved in the last tick in which they could.
	walked   int       // Units since the start of the stage.
	dying    int       // Ticks that are left of the death, or 0.
}

// world is one stage. It has no pointers except for the slices of events and the rules, so a copy of it goes
// on in the same way as the original.
type world struct {
	rules  *rules
	kind   worldKind
	stage  int // From 1 to 50. A bonus stage or a boss has the number of the stage before it.
	w, h   int
	n      int // The number of the next tick.
	state  state
	dice   dice
	events []event

	tiles  [maxCells]tile
	player player
	powers powers

	bombs      [maxBombs + maxSlag]bomb
	bombGrid   [maxCells]uint8     // The number of the bomb on a tile plus 1, or 0.
	numPlaced  int                 // Bombs so far.
	blasts     [2 * maxBombs]blast // A bomb can be placed and exploded between two steps.
	numBlasts  int
	flames     [maxCells]uint8 // Steps for which a tile still burns.
	flameArms  [maxCells]uint8 // The directions in which the flame goes on, as bits. For the look only.
	flameChain [maxCells]uint16
	burning    [maxCells]uint8 // The same as flames, for bricks.
	burnDir    [maxCells]direction

	enemies   [maxEnemies]enemy
	isCleared bool // Whether evAllDead was reported.
	killStart int  // The tick of the first kill in the window, and the number of kills in it.
	killCount int

	timeLeft int // In units.
	points   int // Since the start of the stage.

	secret secretState
	extras extras
}

// newWorld returns the start of a stage. The same rules, stage, power-ups, seed and moves always have the
// same result.
func newWorld(r *rules, stage int, p powers, seed uint64) *world {
	w := emptyWorld(r, kindStage, stage, p, seed)
	w.timeLeft = stageTime
	w.buildStage()
	w.buildExtras()
	return w
}

// newBonusWorld returns the bonus stage that comes after a stage.
func newBonusWorld(r *rules, stage int, p powers, seed uint64) *world {
	w := emptyWorld(r, kindBonus, stage, p, seed)
	w.timeLeft = bonusTime
	w.buildWalls()
	w.fillBonus()
	return w
}

func emptyWorld(r *rules, kind worldKind, stage int, p powers, seed uint64) *world {
	w := &world{
		rules: r, kind: kind, stage: stage, w: arenaW, h: arenaH,
		dice: newDice(seed, 1985), events: make([]event, 0, 256), powers: p, killStart: -killWindowTicks,
	}
	w.player.place = placeAt(1, 1)
	w.player.dir = dirRight
	w.extras.isOn = !r.isClassic
	w.extras.dice = newDice(seed, 2026)
	return w
}

// clone returns a copy that goes on in the same way.
func (w *world) clone() *world {
	c := *w
	c.events = make([]event, 0, cap(w.events))
	return &c
}

func (w *world) cell(x, y int) int { return y*w.w + x }

func (w *world) xy(cell int) (x, y int) { return cell % w.w, cell / w.w }

func (w *world) cellOf(p place) int { return p.y*w.w + p.x }

// next returns the tile next to another one.
func (w *world) next(cell int, d direction) int {
	dx, dy := d.delta()
	return cell + dy*w.w + dx
}

func (w *world) isSolid(cell int) bool { return w.tiles[cell] == tileSolid }

// isPlain reports whether a tile is floor without a bomb or a hole.
func (w *world) isPlain(cell int) bool {
	return w.tiles[cell] == tileFloor && w.bombGrid[cell] == 0 && !w.isHole(cell)
}

func (w *world) stageRules() *stageRules { return &stages[w.stage-1] }

func (w *world) emit(e event) {
	if len(w.events) < cap(w.events) {
		w.events = append(w.events, e)
	}
}

// tick moves the world forward by one tick. The events are for sounds, effects and the score. They are
// valid until the next tick.
func (w *world) tick(in move) []event {
	w.events = w.events[:0]
	if w.state != statePlaying {
		return nil
	}
	w.movePlayer(in)
	w.tickBombs()
	w.tickEnemies()
	w.tickExtras()
	w.tickTime()
	w.tickSecret()
	w.checkEnd()
	step := stepTicks
	if w.kind == kindBonus {
		step = bonusStepTicks
	}
	if w.state == statePlaying && w.n%step == 0 {
		w.stepFlames()
	}
	w.n++
	return w.events
}

// tickTime counts the time of the stage down.
func (w *world) tickTime() {
	if (w.n+1)%timeUnitTicks != 0 || w.timeLeft == 0 {
		return
	}
	w.timeLeft--
	switch {
	case w.kind == kindBonus:
	case w.timeLeft == shortTime:
		w.emit(event{kind: evTimeShort})
	case w.timeLeft == 0:
		w.emit(event{kind: evTimeOver})
		if w.kind == kindStage {
			w.enemies = [maxEnemies]enemy{}
			for range maxEnemies {
				w.addLateEnemy(typeSpark, w.freeCell(&w.dice, 1))
			}
		}
	}
}

const shortTime = 30 // In units.

// checkEnd checks whether the player is dead or has won.
func (w *world) checkEnd() {
	p := &w.player
	if p.dying > 0 {
		if p.dying--; p.dying == 0 {
			w.state = stateDied
		}
		return
	}
	isWon := false
	switch w.kind {
	case kindStage:
		isWon = w.isOnExit() && w.numLiving() == 0
	case kindBonus:
		isWon = w.timeLeft == 0
	case kindBoss:
		isWon = w.isBossGone()
	}
	if isWon {
		w.state = stateWon
		w.emit(event{kind: evWon, cell: w.cellOf(p.place)})
	}
}

// isOnExit reports whether the player is at the center of the exit.
func (w *world) isOnExit() bool {
	return w.player.isCenter() && w.tiles[w.cellOf(w.player.place)] == tileExit
}

// isDying reports whether the player is dead or dies.
func (w *world) isDying() bool { return w.player.dying > 0 || w.state == stateDied }

// killPlayer lets the player die, unless nothing can kill them now.
func (w *world) killPlayer() {
	if w.isDying() || w.powers.Mystery > 0 || w.kind == kindBonus || w.isBossDying() {
		return
	}
	w.player.dying = deathTicks
	w.player.isMoving = false
	w.emit(event{kind: evPlayerDied, cell: w.cellOf(w.player.place)})
}

// giveUp kills the player whatever they have.
func (w *world) giveUp() []event {
	w.events = w.events[:0]
	if w.state == statePlaying && !w.isDying() {
		w.player.dying = deathTicks
		w.player.isMoving = false
		w.emit(event{kind: evPlayerDied, cell: w.cellOf(w.player.place)})
	}
	return w.events
}
