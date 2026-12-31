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

// hit is what blocks a way.
type hit uint8

const (
	hitNone    hit = iota
	hitWall        // A solid tile, a brick or a hole.
	hitSpecial     // A bomb, or the brick with the exit or the power-up.
)

// playerHit returns what blocks a tile for the player.
func (w *world) playerHit(cell int) hit {
	switch w.tiles[cell] {
	case tileSolid:
		return hitWall
	case tileBrick:
		if !w.powers.WallPass {
			return hitWall
		}
	case tileExitBrick, tilePowerBrick:
		if !w.powers.WallPass {
			return hitSpecial
		}
	}
	if w.bombGrid[cell] != 0 && !w.powers.BombPass {
		return hitSpecial
	}
	if w.isHole(cell) && !w.powers.WallPass {
		return hitWall
	}
	return hitNone
}

// stepPlayer moves a place by 1 unit like the player, and reports whether the way was free.
func (w *world) stepPlayer(p *place, d direction) bool {
	if !p.before(d) {
		if w.playerHit(w.next(w.cellOf(*p), d)) != hitNone {
			return false
		}
		p.adjust(d)
	}
	p.go1(d)
	return true
}

// canMove reports whether the player can go in a direction, at least to the center of the tile.
func (w *world) canMove(d direction) bool {
	return d != dirNone && (w.player.before(d) || w.isOpen(d))
}

// isOpen reports whether the player can go to the next tile.
func (w *world) isOpen(d direction) bool {
	next := w.next(w.cellOf(w.player.place), d)
	return w.playerHit(next) == hitNone || w.canKick(next, d)
}

// playerMoves reports whether the player moves in this tick. It is slower without the power-up.
func (w *world) playerMoves() bool { return w.powers.Speed || w.n%4 != 0 }

// movePlayer does what the player wants, and takes what is on their tile.
func (w *world) movePlayer(in move) {
	p := &w.player
	if w.powers.Mystery > 0 && !w.isDying() {
		if w.powers.Mystery--; w.powers.Mystery == 0 {
			w.emit(event{kind: evMysteryEnds, cell: w.cellOf(p.place)})
		}
	}
	if w.isDying() {
		return
	}
	in.dir = w.slideOnIce(in.dir)
	if in.dir != dirNone {
		p.dir = in.dir
	} else if in.look != dirNone {
		p.dir = in.look
	}
	w.trackWalk(in.dir)
	if w.playerMoves() {
		p.isMoving = false
		if in.dir != dirNone {
			w.tryKick(in.dir)
			before := p.place
			if w.stepPlayer(&p.place, in.dir) {
				w.extras.glide = in.dir
				p.isMoving = true
				if p.walked++; p.walked%halfUnit == 0 && p.walked/halfUnit%2 == 0 {
					w.emit(event{kind: evStep, cell: w.cellOf(p.place)})
				}
				w.leaveTile(w.cellOf(before))
				w.enterPortal(in.dir)
			} else {
				w.extras.glide = dirNone
			}
		} else {
			w.extras.glide = dirNone
		}
	}
	w.takePower()
	if in.bomb {
		w.placeBomb()
	}
	if in.detonate {
		w.detonate()
	}
	if in.throw {
		w.throwBomb()
	}
}

// takePower gives the player the power-up at their place.
func (w *world) takePower() {
	cell := w.cellOf(w.player.place)
	if !w.player.isCenter() {
		return
	}
	var up power
	switch w.tiles[cell] {
	case tilePower:
		up = w.stageRules().power
	case tileItem:
		up = w.extras.items[cell]
	default:
		return
	}
	w.tiles[cell] = tileFloor
	w.powers.add(up)
	w.points += powerPoints
	w.emit(event{kind: evPowerTaken, cell: cell, n: int(up)})
}
