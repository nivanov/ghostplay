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

// enemy is one of the places for enemies. It is free if the type is noEnemy.
type enemy struct {
	place
	typ  enemyType
	dir  direction
	wait int // Ticks until it starts to move.
	dead int // Ticks since it was killed that are left, or 0.
	stun int
	sees int // Ticks for which it still shows that it has seen the player.

	look  uint8 // For types 1 to 6. The spec describes all of these.
	left  int
	blind int // For types 7 and 8.
	steps uint8
	isLH  bool // Whether its hand is the left one.
}

func (e *enemy) isLiving() bool { return e.typ != noEnemy && e.dead == 0 }

const seesTicks = 30

// numLiving returns the number of the enemies that are alive.
func (w *world) numLiving() int {
	n := 0
	for i := range w.enemies {
		if w.enemies[i].isLiving() {
			n++
		}
	}
	return n
}

// addEnemy puts an enemy on a tile if there is a place for it.
func (w *world) addEnemy(t enemyType, cell, wait int) bool {
	for i := range w.enemies {
		if e := &w.enemies[i]; e.typ == noEnemy {
			x, y := w.xy(cell)
			*e = enemy{place: placeAt(x, y), typ: t, dir: w.dice.direction(), wait: wait}
			return true
		}
	}
	return false
}

// addLateEnemy adds an enemy after the start. It waits for a moment.
func (w *world) addLateEnemy(t enemyType, cell int) bool {
	if !w.addEnemy(t, cell, waitTicks) {
		return false
	}
	w.isCleared = false
	w.emit(event{kind: evEnemy, cell: cell, typ: t})
	return true
}

// releaseEnemies lets enemies out of the exit or a power-up until all places are taken.
func (w *world) releaseEnemies(cell int) {
	for w.addLateEnemy(w.stageRules().exitType(), cell) {
	}
}

// fillBonus adds the enemies of a bonus stage until all places are taken.
func (w *world) fillBonus() {
	for w.addLateEnemy(enemyType(min(max(w.stage/5, 1), numTypes)), w.freeCell(&w.dice, 1)) {
	}
}

// killEnemy kills an enemy, and counts the points.
func (w *world) killEnemy(e *enemy, chain uint16) {
	if w.n >= w.killStart+killWindowTicks {
		w.killStart, w.killCount = w.n, 0
	}
	points := killPoints[min(int(e.typ)-1+w.killCount, len(killPoints)-1)]
	w.killCount++
	w.points += points
	w.secret.countKill()
	e.dead = corpseTicks
	w.emit(event{kind: evKill, cell: w.cellOf(e.place), n: points, typ: e.typ, dir: e.dir})
	w.countChainKill(chain)
}

// tickEnemies moves all enemies.
func (w *world) tickEnemies() {
	for i := range w.enemies {
		e := &w.enemies[i]
		switch {
		case e.typ == noEnemy:
			continue
		case e.dead > 0:
			if e.dead--; e.dead == 0 {
				*e = enemy{}
			}
			continue
		case e.wait > 0:
			e.wait--
			continue // It can't kill yet.
		case e.stun > 0:
			e.stun--
		default:
			e.sees = max(e.sees-1, 0)
			if e.typ >= typeFang {
				w.hunt(e)
			} else if e.typ.moves(w.n) {
				w.wander(e)
			}
		}
		if e.x == w.player.x && e.y == w.player.y {
			w.killPlayer()
		}
	}
	if w.kind == kindBonus {
		w.fillBonus()
	}
	if w.kind == kindStage && !w.isCleared && w.numLiving() == 0 {
		w.isCleared = true
		w.emit(event{kind: evAllDead, cell: w.cellOf(w.player.place)})
	}
}

// lookFor turns an enemy to the player if they are in the same column or row. It sees through walls.
func (w *world) lookFor(e *enemy) {
	p, t := &w.player, &enemyTypes[e.typ]
	if w.isDying() {
		return
	}
	if t.looksInCol && e.x == p.x {
		e.dir, e.sees = dirUp, seesTicks
		if e.y < p.y {
			e.dir = dirDown
		}
	}
	if t.looksInRow && e.y == p.y {
		e.dir, e.sees = dirLeft, seesTicks
		if e.x < p.x {
			e.dir = dirRight
		}
	}
}

// wander moves an enemy of the types 1 to 6.
func (w *world) wander(e *enemy) {
	e.look--
	if e.look < enemyTypes[e.typ].lookLimit {
		w.lookFor(e)
	}
	if e.left == 0 {
		e.left = 32 * (1 + w.dice.intN(4))
		e.dir = w.dice.direction()
		return
	}
	e.left--
	switch w.stepEnemy(e) {
	case hitWall:
		e.left = 0
	case hitSpecial:
		e.dir, e.look, e.left = e.dir.opposite(), 0, 96
	}
}

// hunt moves an enemy of the types 7 and 8.
func (w *world) hunt(e *enemy) {
	if e.blind > 0 {
		if e.blind--; e.blind == 0 {
			return
		}
	} else {
		w.lookFor(e)
	}
	if side := e.handSide(); e.isCenter() && w.enemyHit(e.typ, w.next(w.cellOf(e.place), side)) == hitNone {
		e.dir, e.isLH, e.steps = side, !e.isLH, 0
	}
	if e.steps++; e.steps >= 31 {
		e.isLH = !e.isLH
	}
	switch w.stepEnemy(e) {
	case hitWall:
		e.dir = e.dir%4 + 1
	case hitSpecial:
		e.dir, e.blind = e.dir.opposite(), 96
	}
}

// handSide returns the direction of the hand of a hunter.
func (e *enemy) handSide() direction {
	right := (e.dir+2)%4 + 1 // Down for right, right for up, and so on.
	if e.isLH {
		return right.opposite()
	}
	return right
}

// enemyHit returns what blocks a tile for an enemy.
func (w *world) enemyHit(t enemyType, cell int) hit {
	switch w.tiles[cell] {
	case tileSolid:
		return hitWall
	case tileBrick:
		if !enemyTypes[t].passesBrick {
			return hitWall
		}
	case tileExitBrick, tilePowerBrick:
		return hitSpecial
	}
	if w.bombGrid[cell] != 0 {
		return hitSpecial
	}
	if w.isHole(cell) && !enemyTypes[t].passesBrick {
		return hitWall
	}
	return hitNone
}

// stepEnemy moves an enemy by 1 unit, and returns what blocks its way.
func (w *world) stepEnemy(e *enemy) hit {
	if !e.before(e.dir) {
		if h := w.enemyHit(e.typ, w.next(w.cellOf(e.place), e.dir)); h != hitNone {
			return h
		}
		e.adjust(e.dir)
	}
	e.go1(e.dir)
	return hitNone
}
