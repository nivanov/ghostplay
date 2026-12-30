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

// Size of an actor and of a cell in characters. An actor is 2 cells wide.
const (
	actorW = 4
	actorH = 2
	cellW  = 2
	cellH  = 2
)

// cellProp is a set of properties of a cell.
type cellProp uint8

const (
	isWall     cellProp = 1 << iota // Blocks everything.
	stopsFall                       // Holds an actor that is falling.
	holdsActor                      // Holds an actor that isn't falling.
	isLadder
	isLava
	wasBrick // A hole. The guards don't know about it when they look for a way.
)

var cellProps = [numCells]cellProp{
	cellSolid:   isWall | stopsFall | holdsActor,
	cellBrick:   isWall | stopsFall | holdsActor,
	cellHole:    wasBrick,
	cellFloor:   holdsActor,
	cellLadderL: isLadder | stopsFall | holdsActor,
	cellLadderR: isLadder | stopsFall | holdsActor,
	cellLava1:   isLava,
	cellLava2:   isLava,
	cellLava3:   isLava,
	cellLava4:   isLava,
}

// is reports whether c has at least one of the properties.
func (c cell) is(p cellProp) bool { return cellProps[c]&p != 0 }

// direction is where an actor or a bullet moves.
type direction uint8

const (
	dirNone direction = iota
	dirLeft
	dirRight
	dirUp
	dirDown
)

func (d direction) opposite() direction {
	switch d {
	case dirLeft:
		return dirRight
	case dirRight:
		return dirLeft
	case dirUp:
		return dirDown
	case dirDown:
		return dirUp
	default:
		return dirNone
	}
}

// delta returns the change of the column and the row for one step in the direction.
func (d direction) delta() (dx, dy int) {
	switch d {
	case dirLeft:
		return -1, 0
	case dirRight:
		return 1, 0
	case dirUp:
		return 0, -1
	case dirDown:
		return 0, 1
	default:
		return 0, 0
	}
}

// pose is how an actor is drawn.
type pose uint8

const (
	poseStand pose = iota
	poseRun
	poseClimb
	poseFall
	poseShoot
)

// actor is the player or a guard.
type actor struct {
	px, py  int       // The top left character in the field.
	sub     int       // Half a row that was already moved down (1) or up (-1), or 0.
	dir     direction // Where the actor moves or falls, or dirNone if it stands.
	last    direction // The last direction before it stood, fell or shot. It is dirNone at the start.
	falling bool
}

// newActor returns an actor that stands in the given cell and the one to the right.
func newActor(x, y int) actor { return actor{px: x * cellW, py: y * cellH} }

// x returns the column of the left cell.
func (a *actor) x() int { return a.px / cellW }

// y returns the row of the cells.
func (a *actor) y() int { return a.py / cellH }

// isAligned reports whether the actor is exactly on its two cells. Only then it can start to move.
func (a *actor) isAligned() bool { return a.px%cellW == 0 && a.py%cellH == 0 && a.sub == 0 }

func (a *actor) pose() pose {
	switch {
	case a.falling:
		return poseFall
	case a.dir == dirLeft || a.dir == dirRight:
		return poseRun
	case a.dir == dirUp || a.dir == dirDown:
		return poseClimb
	default:
		return poseStand
	}
}

// touches reports whether the actor covers a part of the cell, also while it moves.
func (a *actor) touches(x, y int) bool {
	// Compare half rows, because the actor can be halfway to the next row.
	top, cellTop := a.py*2+a.sub, y*cellH*2
	return a.px < (x+1)*cellW && x*cellW < a.px+actorW && top < cellTop+cellH*2 && cellTop < top+actorH*2
}

// step moves the actor by 1 column or by half a row. The rules are checked only before an actor starts
// to move to the next cell.
func (a *actor) step() {
	dx, dy := a.dir.delta()
	a.px += dx
	if a.sub += dy; a.sub == 2 || a.sub == -2 {
		a.py += dy
		a.sub = 0
	}
	if a.dir != dirNone && !a.falling {
		a.last = a.dir
	}
}

// The movement rules for an actor whose left cell is (x, y). The border of the map is solid, so an actor
// never gets to the last row or column.

// canFall reports whether an actor starts to fall, or continues if it is already falling. Floors don't
// hold an actor that is falling.
func (w *world) canFall(x, y int, falling bool) bool {
	l, r := w.cells[x][y], w.cells[x+1][y]
	belowL, belowR := w.cells[x][y+1], w.cells[x+1][y+1]
	if falling {
		return !belowL.is(stopsFall) && !belowR.is(stopsFall) && !(l.is(isLava) && r.is(isLava))
	}
	return !belowL.is(holdsActor) && !belowR.is(holdsActor) && !l.is(isLadder) && !r.is(isLadder)
}

func (w *world) canGoLeft(x, y int) bool { return x > 0 && !w.cells[x-1][y].is(isWall) }

func (w *world) canGoRight(x, y int) bool { return x+2 < mapW && !w.cells[x+2][y].is(isWall) }

func (w *world) canGoUp(x, y int) bool {
	return y > 0 && w.cells[x][y].is(isLadder) && w.cells[x+1][y].is(isLadder) &&
		!w.blocksUp(w.cells[x][y-1]) && !w.blocksUp(w.cells[x+1][y-1])
}

// blocksUp reports whether an actor can't climb into c.
func (w *world) blocksUp(c cell) bool {
	return c.is(isWall) || (c == cellDoorL || c == cellDoorR) && !w.doorOpen
}

func (w *world) canGoDown(x, y int) bool {
	return w.cells[x][y+1].is(isLadder) && w.cells[x+1][y+1].is(isLadder)
}

// isAtLadder reports whether an actor is exactly on a ladder or on top of one.
func (w *world) isAtLadder(x, y int) bool {
	return w.cells[x][y] == cellLadderL && w.cells[x+1][y] == cellLadderR ||
		w.cells[x][y+1] == cellLadderL && w.cells[x+1][y+1] == cellLadderR
}

// canDrop reports whether an actor can let go of the lower end of a ladder.
func (w *world) canDrop(x, y int) bool {
	return w.isOnLadder(x, y) && !w.cells[x][y+1].is(holdsActor) && !w.cells[x+1][y+1].is(holdsActor)
}

// route returns the direction in which an actor has to move to go to d, or dirNone if it can't. It is
// d or, for an actor that is 1 cell beside the ladder that it wants to climb, the way to the ladder.
func (w *world) route(x, y int, d direction) direction {
	switch d {
	case dirLeft:
		if w.canGoLeft(x, y) {
			return d
		}
	case dirRight:
		if w.canGoRight(x, y) {
			return d
		}
	case dirUp:
		if w.canGoUp(x, y) {
			return d
		}
		return w.routeToLadder(x, y, y, w.canGoUp)
	case dirDown:
		if w.canGoDown(x, y) {
			return d
		}
		return w.routeToLadder(x, y, y+1, w.canGoDown)
	}
	return dirNone
}

// routeToLadder returns the direction to the ladder in row ladderY of which the actor covers one half.
func (w *world) routeToLadder(x, y, ladderY int, canClimb func(x, y int) bool) direction {
	switch {
	case w.cells[x][ladderY] == cellLadderR && w.canGoLeft(x, y) && canClimb(x-1, y):
		return dirLeft
	case w.cells[x+1][ladderY] == cellLadderL && w.canGoRight(x, y) && canClimb(x+1, y):
		return dirRight
	default:
		return dirNone
	}
}
