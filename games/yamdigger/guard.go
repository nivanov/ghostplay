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

const (
	minYamSteps = 24
	maxYamSteps = 74
	rebornTicks = 8
	guardTicks  = 3 // Time between two steps of a guard.
)

// guard is an actor that runs after the player.
type guard struct {
	actor
	startX int // In row 0.
	reborn int // Ticks until the guard is reborn, from rebornTicks down to 1, or 0 if it is alive.

	hasYam   bool
	yamHome  place // Where the yam was at the start of the level.
	yamSteps int   // Moves until the guard drops the yam.
	// The cell of the last drop. Until the guard has left it and the one to the right, it can't take
	// a yam.
	hasDropped   bool
	dropX, dropY int
}

func newGuard(startX int) guard { return guard{actor: newActor(startX, 0), startX: startX} }

// moveGuards moves one of the guards by one step, or none in the last tick of guardTicks. So the guards
// have 1/3 of the speed of the player, as in LAND.
func (w *world) moveGuards() {
	i := (w.ticks - 1) % guardTicks
	if i >= len(w.guards) {
		return
	}
	if g := &w.guards[i]; g.reborn == 0 {
		w.moveGuard(g, &w.guards[1-i])
	}
}

func (w *world) moveGuard(g, other *guard) {
	if g.isAligned() {
		x, y := g.x(), g.y()
		if g.falling = w.canFall(x, y, g.falling); g.falling {
			g.dir = dirDown // The other guard isn't in the way, because nobody can stand on it.
		} else if g.dir = w.route(x, y, w.chooseMove(g)); w.isBlocked(g, other) {
			g.dir = dirNone
		}
	}
	g.step()
	if g.hasYam {
		w.carryYam(g)
	} else {
		w.takeGuardYam(g)
	}
}

// isBlocked reports whether the other guard is in the way to the next cell. The guards can be in the same
// place only after a fall. Then the second one waits while the first one leaves.
func (w *world) isBlocked(g, other *guard) bool {
	if g.dir == dirNone {
		return false
	}
	if g.overlaps(&other.actor) {
		return g == &w.guards[1] && other.reborn == 0 && other.dir != dirNone
	}
	next := g.actor
	dx, dy := g.dir.delta()
	next.px += dx * cellW
	next.py += dy * cellH
	return next.overlaps(&other.actor)
}

func (a *actor) overlaps(b *actor) bool {
	return abs(a.px-b.px) < actorW && abs((a.py-b.py)*2+a.sub-b.sub) < actorH*2
}

func abs(n int) int { return max(n, -n) }

// takeGuardYam gives the guard a yam from one of its cells.
func (w *world) takeGuardYam(g *guard) {
	x, y := g.x(), g.y()
	if g.hasDropped {
		if y == g.dropY && abs(x-g.dropX) < 2 {
			return
		}
		g.hasDropped = false
	}
	for i := x; i <= x+1; i++ {
		if w.cells[i][y] == cellYam {
			g.yamHome = w.yamHome(i, y)
			w.removeYam(i, y)
			g.hasYam = true
			g.yamSteps = minYamSteps + w.randInt(maxYamSteps-minYamSteps+1)
			w.addEvent(evGuardYam, i, y)
			return
		}
	}
}

// carryYam counts the moves of a guard with a yam, and drops the yam after the last one, as soon as
// there is a place for it.
func (w *world) carryYam(g *guard) {
	if !g.isAligned() {
		return
	}
	if g.dir != dirNone && g.yamSteps > 0 {
		g.yamSteps--
	}
	x, y := g.x(), g.y()
	if g.yamSteps > 0 || w.cells[x][y] != cellEmpty || !w.cells[x][y+1].is(holdsActor) {
		return
	}
	w.cells[x][y] = cellYam
	w.yamHomes[x][y] = g.yamHome
	g.hasYam = false
	g.hasDropped, g.dropX, g.dropY = true, x, y
	w.addEvent(evGuardDrop, x, y)
}

// killGuard sends the guard back to its start position. If it has a yam, the yam is gone.
func (w *world) killGuard(g *guard) {
	w.addEvent(evGuardKilled, g.x(), g.y())
	if g.hasYam {
		w.yamsLeft--
	}
	*g = newGuard(g.startX)
	g.reborn = rebornTicks + 1 // updateGuards already counts down in this tick.
}

// updateGuards kills the guards in lava, and counts down for those that are being reborn.
func (w *world) updateGuards() {
	for i := range w.guards {
		g := &w.guards[i]
		if g.reborn == 0 && w.isInLava(&g.actor) {
			w.killGuard(g)
		}
		if g.reborn > 0 {
			g.reborn--
		}
	}
}

// isCaught reports whether a guard has caught the player.
func (w *world) isCaught() bool {
	p := &w.player
	for i := range w.guards {
		g := &w.guards[i]
		if g.reborn == 0 && abs(g.px-p.px) <= 2 && abs(g.py-p.py) <= 1 {
			return true
		}
	}
	return false
}

// chooseMove returns where an aligned guard that doesn't fall wants to go. This is the AI of the 1983
// game: it goes straight to the player if they are on the same floor. Otherwise it takes the way up or
// down from its own floor that ends closest to the row of the player. It isn't the shortest path.
func (w *world) chooseMove(g *guard) direction {
	if w.canWalkToPlayer(g) {
		if g.px < w.player.px {
			return dirRight
		}
		return dirLeft
	}

	x, y := g.x(), g.y()
	left, right := w.floorEnds(x, y)
	s := scan{w: w, x: x, y: y, playerY: w.player.y(), rating: maxRating}
	s.column(x, dirDown, dirUp)
	for i := left; i < x; i++ {
		s.column(i, dirLeft, dirLeft)
	}
	for i := right; i > x; i-- {
		s.column(i, dirRight, dirRight)
	}
	return s.best
}

// canWalkToPlayer reports whether there is a floor or a ladder in all columns from the guard to the
// player. Walls on the way are ignored.
func (w *world) canWalkToPlayer(g *guard) bool {
	x, y := g.x(), g.y()
	if y != w.player.y() || w.player.falling {
		return false
	}
	for to := w.player.x(); x != to; {
		if w.mapFalls(x, y, false) {
			return false
		}
		if x < to {
			x++
		} else {
			x--
		}
	}
	return true
}

// floorEnds returns the first and the last column that a guard can get to from (x, y) in its row. If
// the floor ends there, this includes the first column without a floor.
func (w *world) floorEnds(x, y int) (left, right int) {
	left, right = x, x
	for w.canGoLeft(left, y) {
		left--
		if w.mapFalls(left, y, false) {
			break
		}
	}
	for w.canGoRight(right, y) {
		right++
		if w.mapFalls(right, y, false) {
			break
		}
	}
	return left, right
}

// mapFalls is like canFall for the map without holes, which the guards don't know about. For them,
// lava is like an empty cell.
func (w *world) mapFalls(x, y int, falling bool) bool {
	belowL, belowR := w.cells[x][y+1], w.cells[x+1][y+1]
	if falling {
		return !belowL.is(stopsFall|wasBrick) && !belowR.is(stopsFall|wasBrick)
	}
	return !belowL.is(holdsActor|wasBrick) && !belowR.is(holdsActor|wasBrick) &&
		!w.cells[x][y].is(isLadder) && !w.cells[x+1][y].is(isLadder)
}

// Ratings of the paths. Lower is better.
const (
	ratingAbove = 100 // The path ends above the player.
	ratingBelow = 200
	maxRating   = 255
)

// scan looks for the best path up or down from the floor of a guard.
type scan struct {
	w       *world
	x, y    int // Of the guard.
	playerY int
	rating  int       // Of the best path.
	best    direction // First direction of the best path, or dirNone.
}

// column rates the paths down and up from a column of the floor. The directions are what the guard has
// to do to take them.
func (s *scan) column(x int, down, up direction) {
	if y, ok := s.down(x); ok {
		s.rate(x, y, down)
	}
	if y, ok := s.up(x); ok {
		s.rate(x, y, up)
	}
}

func (s *scan) rate(x, y int, d direction) {
	var rating int
	switch {
	case y == s.playerY:
		rating = abs(x - s.x)
	case y < s.playerY:
		rating = ratingAbove + s.playerY - y
	default:
		rating = ratingBelow + y - s.playerY
	}
	if rating < s.rating {
		s.rating, s.best = rating, d
	}
}

// down returns the row where the path down ends, or false if there is none. As in the 1983 game, a
// guard on a ladder can end it at once, but one that stands on top of a ladder goes down.
func (s *scan) down(x int) (endY int, ok bool) {
	w := s.w
	falling := false
	for y := s.y; ; y++ {
		falling = w.mapFalls(x, y, falling)
		if !falling && !w.canGoDown(x, y) {
			return y, y > s.y
		}
		if !falling && y >= s.playerY && (y > s.y || w.isOnLadder(x, y)) && w.canStepOff(x, y) {
			return y, true
		}
	}
}

// up returns the row where the path up ends, or false if there is none.
func (s *scan) up(x int) (endY int, ok bool) {
	y := s.y
	for s.w.canGoUp(x, y) {
		y--
		if y <= s.playerY && s.w.canStepOff(x, y) {
			break
		}
	}
	return y, y < s.y
}

func (w *world) isOnLadder(x, y int) bool {
	return w.cells[x][y].is(isLadder) || w.cells[x+1][y].is(isLadder)
}

// canStepOff reports whether there is a floor to the left or right of an actor.
func (w *world) canStepOff(x, y int) bool {
	return w.canGoLeft(x, y) && w.cells[x-1][y+1].is(holdsActor|wasBrick) ||
		w.canGoRight(x, y) && w.cells[x+2][y+1].is(holdsActor|wasBrick)
}
