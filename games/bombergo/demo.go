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

import gp "github.com/nivanov/ghostplay"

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

// The arena on the title screen, which plays by itself with the real rules.

// newDemoWorld returns a small arena of a world with its hazard. The size in tiles must be odd.
func newDemoWorld(number, w, h int, seed uint64) *world {
	p := powers{Bombs: 3, Flame: 2, Speed: true, Kick: true}
	d := emptyWorld(normalRules, kindStage, number*10-5, p, seed)
	d.w, d.h, d.timeLeft = w, h, stageTime
	d.buildWalls()
	numFloor := (w - 2) * (h - 2) * 3 / 4
	d.tiles[d.freeCell(&d.dice, 5)] = tileExitBrick
	d.tiles[d.freeCell(&d.dice, 5)] = tilePowerBrick
	for range numFloor / 4 {
		d.tiles[d.freeCell(&d.dice, 1)] = tileBrick
	}
	for i := range max(numFloor/14, 2) {
		d.addEnemy(typePuff+enemyType((i*3+number-1)%numTypes), d.freeCell(&d.dice, 5), 0)
	}
	switch number {
	case 1:
		d.growPatch(groundGrass, 3, 6)
		d.growPatch(groundGrass, 3, 6)
	case 2:
		d.addBelts(2)
	case 3:
		d.growPatch(groundIce, 5, 8)
		d.growPatch(groundIce, 5, 8)
	case 4:
		d.addPortals()
	case 5:
		for range numFloor / 8 {
			d.extras.ground[d.hazardCell()] = groundCrack
		}
	}
	return d
}

// pilot plays the arena on the title screen. It only knows which tiles the bombs that lie there can reach.
type pilot struct {
	dir  direction
	last int // The tile where it decided the last time.
	wait int
}

// next returns what the player does in the next tick.
func (p *pilot) next(w *world) move {
	pl := &w.player
	cell := w.cellOf(pl.place)
	if p.wait > 0 {
		p.wait--
	}
	if !pl.isCenter() || cell == p.last && p.wait > 0 && p.dir == dirNone {
		if p.dir != dirNone && !w.canMove(p.dir) {
			p.dir = dirNone
		}
		return move{dir: p.dir}
	}
	p.last = cell
	danger := w.dangerMap(-1)
	if danger[cell] {
		p.dir, _ = w.wayOut(danger)
		p.wait = 4
		return move{dir: p.dir}
	}
	if w.bombsLeft() > 0 && w.isPlain(cell) && w.isWorthABomb(cell) {
		danger = w.dangerMap(cell)
		if d, ok := w.wayOut(danger); ok {
			p.dir = d
			return move{dir: d, bomb: true}
		}
	}
	p.dir, p.wait = dirNone, 12
	first := gp.RandFloat(0, 4)
	for i := range 4 {
		d := dirRight + direction((int(first)+i)%4)
		next := w.next(cell, d)
		if w.isOpen(d) && !danger[next] && !w.isHot(next) && !w.isEnemyNear(next) && (d != pl.dir.opposite() || i == 3) {
			p.dir = d
			break
		}
	}
	return move{dir: p.dir}
}

// isEnemyNear reports whether an enemy is on a tile or next to it.
func (w *world) isEnemyNear(cell int) bool {
	for i := range w.enemies {
		if e := &w.enemies[i]; e.isLiving() && w.distance(cell, w.cellOf(e.place)) <= 1 {
			return true
		}
	}
	return false
}

// isWorthABomb reports whether a bomb on a tile would hit a brick, or an enemy that is close.
func (w *world) isWorthABomb(cell int) bool {
	for d := dirRight; d <= dirDown; d++ {
		for i, c := 0, cell; i < w.powers.Flame; i++ {
			c = w.next(c, d)
			if t := w.tiles[c]; t == tileBrick || t == tileExitBrick || t == tilePowerBrick {
				return true
			} else if t != tileFloor {
				break
			}
			if w.isEnemyNear(c) {
				return true
			}
		}
	}
	return false
}

// dangerMap returns the tiles that burn, or will burn when the bombs explode. A bomb on the tile extra counts
// too, unless that is -1.
func (w *world) dangerMap(extra int) *[maxCells]bool {
	var m [maxCells]bool
	mark := func(cell int) {
		m[cell] = true
		for d := dirRight; d <= dirDown; d++ {
			for i, c := 0, cell; i < w.powers.Flame; i++ {
				if c = w.next(c, d); w.tiles[c] != tileFloor {
					break
				}
				m[c] = true
			}
		}
	}
	for i := range w.w * w.h {
		if w.bombGrid[i] != 0 || i == extra {
			mark(i)
		}
		m[i] = m[i] || w.isHot(i)
	}
	for _, b := range w.blasts[:w.numBlasts] {
		mark(b.cell)
	}
	return &m
}

// wayOut returns the first step to the closest tile without danger, or false if there is none.
func (w *world) wayOut(danger *[maxCells]bool) (direction, bool) {
	start := w.cellOf(w.player.place)
	var first [maxCells]direction
	queue := []int{start}
	for i := 0; i < len(queue); i++ {
		cell := queue[i]
		if !danger[cell] {
			return first[cell], true
		}
		for d := dirRight; d <= dirDown; d++ {
			next := w.next(cell, d)
			if next == start || first[next] != dirNone || w.playerHit(next) != hitNone || w.isHot(next) {
				continue
			}
			if first[next] = first[cell]; cell == start {
				first[next] = d
			}
			queue = append(queue, next)
		}
	}
	return dirNone, false
}
