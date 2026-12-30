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

package analyzer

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

// A place is where an actor can be: a cell ID, plus numCells if the actor is falling.
const (
	numCells  = Width * Height
	numPlaces = 2 * numCells
)

func cellID(x, y int) int { return x*Height + y }

func (p Point) id() int { return cellID(p.X, p.Y) }

// Costs of the ways, in ticks.
const (
	costSide = 2
	costRow  = 4
	costDig  = 6   // More for a step into a brick.
	costLava = 60  // More for a place in lava, which has to flow away first.
	costShot = 4   // For a shot, without the flight of the bullet.
	costLoad = 27  // Between two shots in the same direction.
	holeTime = 320 // The player has to get to a hole in this time before it closes.
	maxCost  = 4000
	noWay    = maxCost
)

type edge struct {
	to   int16
	cost int16
}

// shaft is a way up or down through one or two bricks in the row of the bricks. The player can shoot them
// only from elsewhere in that row, and then has to go to the start of the shaft before the holes close.
type shaft struct {
	from, to  int
	row       int
	min, max  int // Columns of the bricks.
	shootFrom []shootPlace
}

type shootPlace struct {
	place int
	cost  int // For all shots that are needed.
}

// ways are all moves between places in a grid, if there are no guards. It is more than what is possible
// in the game: every brick can be shot at any time and also still be there to stand on, and lava doesn't
// kill. So if there is no way here, there is none in the game.
type ways struct {
	out    [numPlaces][6]edge // As [from]. The edges with the cost 0 are unused.
	in     [numPlaces][]edge  // As [to]. The field to is where the edge starts.
	shafts []shaft            // They aren't in out and in.
}

func newWays(g *Grid) *ways {
	w := &ways{}
	var numIn [numPlaces]int
	total := 0
	for x := range Width - 1 {
		for y := range Height - 1 {
			if g[x][y] == Solid || g[x+1][y] == Solid {
				continue
			}
			for _, from := range [2]int{cellID(x, y), cellID(x, y) + numCells} {
				n := w.addMoves(g, x, y, from)
				for _, e := range w.out[from][:n] {
					numIn[e.to]++
				}
				total += n
			}
		}
	}
	buf := make([]edge, total)
	at := 0
	for p, n := range numIn {
		w.in[p] = buf[at : at : at+n]
		at += n
	}
	for from := range w.out {
		for _, e := range w.out[from] {
			if e.cost > 0 {
				w.in[e.to] = append(w.in[e.to], edge{to: int16(from), cost: e.cost})
			}
		}
	}
	for i := range w.shafts {
		w.shafts[i].findShootPlaces(g)
	}
	return w
}

func (s *shaft) findShootPlaces(g *Grid) {
	find := func(x, dx, near, far int) {
		bricks := 0
		for c := near; c != far+dx; c += dx {
			if g[c][s.row] == Brick {
				bricks++
			}
		}
		for x > 0 && x < Width-2 && g[x][s.row] != Solid && g[x+1][s.row] != Solid {
			cost := (bricks-1)*costLoad + costShot + 2*abs(near-x)
			s.shootFrom = append(s.shootFrom, shootPlace{cellID(x, s.row), cost})
			// From the next place, the player also has to shoot a brick that was in this one.
			c := x
			if dx > 0 {
				c++
			}
			if g[c][s.row] == Brick {
				bricks++
			}
			x -= dx
		}
	}
	find(s.min-2, 1, s.min, s.max)
	find(s.max+1, -1, s.max, s.min)
}

func abs(n int) int { return max(n, -n) }

// addMoves adds the moves from a place, and returns how many there are.
func (w *ways) addMoves(g *Grid, x, y, from int) int {
	n := 0
	extra := 0
	if g[x][y] == Lava && g[x+1][y] == Lava {
		extra = costLava
	}
	add := func(to, cost int) {
		w.out[from][n] = edge{to: int16(to), cost: int16(cost + extra)}
		n++
	}
	l, r := g[x][y], g[x+1][y]
	belowL, belowR := g[x][y+1], g[x+1][y+1]
	falling := from >= numCells
	holds := func(c Cell) bool { return c.holds() && !(falling && c == Floor) }
	hasBrick := belowL == Brick || belowR == Brick
	isHeld := holds(belowL) || holds(belowR)
	if !falling && (l.isLadder() || r.isLadder()) {
		isHeld, hasBrick = true, false
	}
	addShaft := func(to, row int, l, r Cell) {
		s := shaft{from: from, to: to, row: row, min: x, max: x + 1}
		if l != Brick {
			s.min++
		}
		if r != Brick {
			s.max--
		}
		w.shafts = append(w.shafts, s)
	}
	switch {
	case !isHeld:
		add(cellID(x, y+1)+numCells, costRow)
		return n
	case hasBrick && (belowL == Brick || !holds(belowL)) && (belowR == Brick || !holds(belowR)):
		addShaft(cellID(x, y+1)+numCells, y+1, belowL, belowR)
	}
	if falling { // It lands.
		add(cellID(x, y), 1)
		return n
	}
	side := func(to int, next Cell) {
		switch next {
		case Solid:
		case Brick:
			add(to, costSide+costDig)
		default:
			add(to, costSide)
		}
	}
	if x > 0 {
		side(cellID(x-1, y), g[x-1][y])
	}
	if x+2 < Width {
		side(cellID(x+1, y), g[x+2][y])
	}
	if y > 0 && l.isLadder() && r.isLadder() {
		switch a, b := g[x][y-1], g[x+1][y-1]; {
		case a == Solid || b == Solid:
		case a == Brick || b == Brick:
			addShaft(cellID(x, y-1), y-1, a, b)
		default:
			add(cellID(x, y-1), costRow)
		}
	}
	switch {
	case belowL.isLadder() && belowR.isLadder():
		add(cellID(x, y+1), costRow)
	case !l.isLadder() && !r.isLadder() || belowL.holds() && belowL != Brick || belowR.holds() && belowR != Brick:
	case belowL == Brick || belowR == Brick:
		addShaft(cellID(x, y+1), y+1, belowL, belowR)
	default: // The player lets go of the ladder.
		add(cellID(x, y+1), costRow)
	}
	return n
}

// costs are the costs of the cheapest ways to or from all places. They are noWay if there is none.
type costs [numPlaces]int16

// finder has the buffers for finding the cheapest ways.
type finder struct {
	buckets [maxCost][]int16
	open    int
}

// to sets c to the costs from each place to the nearest of the given places. walks are the costs between all
// places, as [from][to], or nil to find only ways without shafts.
func (f *finder) to(w *ways, c *costs, walks *[numPlaces]costs, places ...int) {
	f.start(c, places)
	for f.run(c, func(p int) []edge { return w.in[p] }); walks != nil; {
		for i := range w.shafts {
			s := &w.shafts[i]
			if c[s.to] == noWay {
				continue
			}
			for _, from := range s.shootFrom {
				if walk := int(walks[from.place][s.from]); from.cost+walk <= holeTime {
					f.add(c, from.place, from.cost+walk+costRow+int(c[s.to]))
				}
			}
		}
		if f.open == 0 {
			break
		}
		f.run(c, func(p int) []edge { return w.in[p] })
	}
}

// from sets c to the costs from a place to each place. It is the opposite of to.
func (f *finder) from(w *ways, c *costs, walks *[numPlaces]costs, place int) {
	f.start(c, []int{place})
	for f.run(c, func(p int) []edge { return w.out[p][:] }); walks != nil; {
		for i := range w.shafts {
			s := &w.shafts[i]
			for _, from := range s.shootFrom {
				if c[from.place] == noWay {
					continue
				}
				if walk := int(walks[from.place][s.from]); from.cost+walk <= holeTime {
					f.add(c, s.to, int(c[from.place])+from.cost+walk+costRow)
				}
			}
		}
		if f.open == 0 {
			break
		}
		f.run(c, func(p int) []edge { return w.out[p][:] })
	}
}

func (f *finder) start(c *costs, places []int) {
	for i := range c {
		c[i] = noWay
	}
	for _, p := range places {
		f.add(c, p, 0)
	}
}

func (f *finder) add(c *costs, p, cost int) {
	if cost < int(c[p]) {
		c[p] = int16(cost)
		f.buckets[cost] = append(f.buckets[cost], int16(p))
		f.open++
	}
}

// run finds the costs of all places that can be reached from those that were added.
func (f *finder) run(c *costs, edges func(p int) []edge) {
	for cost := 0; f.open > 0; cost++ {
		b := &f.buckets[cost]
		for i := 0; i < len(*b); i++ {
			f.open--
			p := int((*b)[i])
			if int(c[p]) != cost {
				continue
			}
			for _, e := range edges(p) {
				if e.cost > 0 {
					f.add(c, int(e.to), cost+int(e.cost))
				}
			}
		}
		*b = (*b)[:0]
	}
}

// touching returns the places in which an actor touches a cell.
func touching(cell int) []int {
	if cell < Height {
		return []int{cell, cell + numCells}
	}
	return []int{cell, cell - Height, cell + numCells, cell - Height + numCells}
}

// touch returns the lowest cost of the places in which an actor touches a cell.
func (c *costs) touch(cell int) int {
	best := noWay
	for _, p := range touching(cell) {
		best = min(best, int(c[p]))
	}
	return best
}
