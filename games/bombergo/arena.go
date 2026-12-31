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

// tile is what is on a place of the arena. Bombs and flames are separate, and are only on floor.
type tile uint8

const (
	tileFloor tile = iota
	tileSolid
	tileBrick
	tileExitBrick // A brick in front of the exit.
	tilePowerBrick
	tileExit
	tilePower
	tileItem // A power-up that no enemies come out of. Only in the Normal mode.
)

// direction has the numbers of the 1985 game.
type direction uint8

const (
	dirNone direction = iota
	dirRight
	dirUp
	dirLeft
	dirDown
)

func (d direction) delta() (dx, dy int) {
	switch d {
	case dirRight:
		return 1, 0
	case dirUp:
		return 0, -1
	case dirLeft:
		return -1, 0
	case dirDown:
		return 0, 1
	default:
		return 0, 0
	}
}

func (d direction) opposite() direction {
	switch d {
	case dirNone:
		return dirNone
	case dirRight, dirUp:
		return d + 2
	default:
		return d - 2
	}
}

func (d direction) isHorizontal() bool { return d == dirRight || d == dirLeft }

// place is the position of an actor: a tile, and the offset in it from 0 to 15.
type place struct{ x, y, u, v int }

func placeAt(x, y int) place { return place{x, y, halfUnit, halfUnit} }

func (p place) isCenter() bool { return p.u == halfUnit && p.v == halfUnit }

// go1 moves a place by 1 unit.
func (p *place) go1(d direction) {
	dx, dy := d.delta()
	p.u, p.v = p.u+dx, p.v+dy
	switch {
	case p.u < 0:
		p.x, p.u = p.x-1, tileUnit-1
	case p.u == tileUnit:
		p.x, p.u = p.x+1, 0
	case p.v < 0:
		p.y, p.v = p.y-1, tileUnit-1
	case p.v == tileUnit:
		p.y, p.v = p.y+1, 0
	}
}

// before reports whether the center of the tile is still ahead in a direction.
func (p place) before(d direction) bool {
	switch d {
	case dirRight:
		return p.u < halfUnit
	case dirLeft:
		return p.u > halfUnit
	case dirUp:
		return p.v > halfUnit
	case dirDown:
		return p.v < halfUnit
	default:
		return false
	}
}

// adjust moves a place by 1 unit towards the center line of the other axis.
func (p *place) adjust(d direction) {
	if d.isHorizontal() {
		p.v += sign(halfUnit - p.v)
	} else {
		p.u += sign(halfUnit - p.u)
	}
}

func sign(n int) int {
	switch {
	case n > 0:
		return 1
	case n < 0:
		return -1
	default:
		return 0
	}
}

func abs(n int) int { return max(n, -n) }

// dice makes random numbers. A copy goes on with the same ones, so a world can be copied.
type dice struct{ pcg rand.PCG }

func newDice(seed, stream uint64) dice { return dice{*rand.NewPCG(seed, stream)} }

// intN returns a number from 0 to n-1.
func (d *dice) intN(n int) int { return int(d.pcg.Uint64() >> 33 * uint64(n) >> 31) }

func (d *dice) direction() direction { return dirRight + direction(d.intN(4)) }

// buildWalls makes the border and the pillars.
func (w *world) buildWalls() {
	for y := range w.h {
		for x := range w.w {
			if x == 0 || y == 0 || x == w.w-1 || y == w.h-1 || x%2 == 0 && y%2 == 0 {
				w.tiles[w.cell(x, y)] = tileSolid
			}
		}
	}
}

// isCorner reports whether a tile is close to where the player starts. Nothing is ever placed there.
func isCorner(x, y int) bool { return x < 3 && y < 3 }

// freeCell returns a random plain floor tile outside of the corner of the player, with x at least minX.
func (w *world) freeCell(d *dice, minX int) int {
	for {
		x, y := minX+d.intN(w.w-1-minX), 1+d.intN(w.h-2)
		if i := w.cell(x, y); w.isPlain(i) && !isCorner(x, y) {
			return i
		}
	}
}

// buildStage makes the arena of a stage and puts the enemies in it.
func (w *world) buildStage() {
	w.buildWalls()
	w.tiles[w.freeCell(&w.dice, 1)] = tileExitBrick
	w.tiles[w.freeCell(&w.dice, 1)] = tilePowerBrick
	for range numBricks(w.stage) {
		w.tiles[w.freeCell(&w.dice, 1)] = tileBrick
	}
	for t, n := range w.stageRules().enemies {
		for range n {
			w.addEnemy(enemyType(t+1), w.freeCell(&w.dice, 5), 0)
		}
	}
}
