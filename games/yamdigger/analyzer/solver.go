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

import (
	"cmp"
	"container/heap"
	"fmt"
	"runtime"
	"slices"
	"sync"
)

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

// The search plays the level from yam to yam. A layer has the best games with the same number of yams
// left. From each of them, the player tries to get to several yams, one after the other. This is an A*
// search with copies of the game, so everything that happens on the way is real: the guards run after the
// player, holes close and lava flows. The games in which a yam is taken get into the lower layers.

// Limits of the search. They count work and not time, so that the result is the same on every computer.
const (
	maxOpeningSteps = 1000 // Moves that are tried on the way to an opening.
	maxFound        = 3    // Games that are kept from the way to one target.
	maxSameMap      = 3    // Games in a layer with the same yams left.
	maxVisits       = 4    // Games in a search with the player in the same place and with the same holes.
	maxRounds       = 6    // How often a layer is searched again after a guard has moved a yam.
	costDoomed      = 3000 // For a yam that the player can't get to anymore.
	waitForYam      = 1000 // Ticks to wait for a guard that has the last yams.
	minutePart      = 32   // Ticks that count as the same time while waiting.
	longWait        = 48   // Ticks.
	costClosing     = 360  // More if the player has to wait until a hole closes.
	maxOpened       = 3    // Openings one after the other before the way to a yam.
	maxOpenings     = 24   // Openings that are tried from a position.
	greedFactor     = 1.3  // How much the search prefers moves in the direction of the target.
)

// press is a key and what was before it.
type press struct {
	before *press
	key    Key
	tick   int // The tick in which the key is pressed. The first one is 1.
}

// position is a game in a layer.
type position struct {
	game  Game
	view  View
	last  *press
	yams  uint64 // Hash of the yams in the map.
	score int    // Expected ticks until the win. Lower is better.
}

type solver struct {
	level  *Level
	beam   int // Positions in a layer.
	tries  int // Targets for each position.
	sweeps int
	steps  int // Moves that are tried on the way to one target.

	plan *planner
}

// solve plays the level with the seed. It returns the last key press of a win, or nil. fewest is the lowest
// number of yams that were left.
//
// It goes through the layers several times. Each sweep takes the next best positions of each layer, so that a
// bad choice near the start doesn't matter for long.
func (s *solver) solve(seed uint64) (win *press, fewest int) {
	first := &position{game: s.level.Start(seed)}
	first.game.Look(&first.view)
	fewest = first.view.YamsLeft
	layers := make([][]*position, fewest+1) // Those that weren't searched yet.
	layers[fewest] = []*position{first}
	workers := newWorkers(s)
	add := func(found []*position) {
		for _, p := range found {
			if !p.view.Won {
				layers[p.view.YamsLeft] = append(layers[p.view.YamsLeft], p)
			} else if win == nil || p.last.tick < win.tick {
				win = p.last
			}
		}
	}
	for range s.sweeps {
		for left := len(layers) - 1; left >= 0; left-- {
			layer := s.next(&layers[left])
			if len(layer) == 0 {
				continue
			}
			isFirst := left < fewest || left == len(layers)-1
			fewest = min(fewest, left)
			found := workers.search(layer)
			add(found)
			if len(found) > 0 || !isFirst && left > fewest {
				continue
			}
			// The player can't get to any yam. Open a way first.
			for range maxOpened {
				add(workers.open(layer))
				layer = s.nextOpened(&layers[left])
				found := workers.search(layer)
				add(found)
				if len(found) > 0 {
					break
				}
			}
		}
		if win != nil {
			break
		}
	}
	if win == nil && Trace {
		for left := range layers {
			if len(layers[left]) > 0 {
				fmt.Println("unsearched", left, len(layers[left]))
				s.trace(layers[left])
				break
			}
		}
	}
	return win, fewest
}

// next takes the positions out of a layer that are worth to go on with.
func (s *solver) next(layer *[]*position) []*position {
	return choose(layer, s.beam, func(p *position) uint64 { return p.yams })
}

// nextOpened is like next for positions after different openings, which don't replace each other.
func (s *solver) nextOpened(layer *[]*position) []*position {
	return choose(layer, 4*s.beam, func(p *position) uint64 { return p.yams ^ hashGrid(&p.view.Grid) })
}

// choose takes the best n positions out of a layer, but only a few for each group.
func choose(layer *[]*position, n int, group func(p *position) uint64) []*position {
	slices.SortStableFunc(*layer, func(a, b *position) int { return cmp.Compare(a.score, b.score) })
	var chosen, rest []*position
	type spot struct {
		group  uint64
		player Point
	}
	sameGroup, sameSpot := map[uint64]int{}, map[spot]bool{}
	for _, p := range *layer {
		at := spot{group(p), p.view.Player}
		if len(chosen) == n || sameGroup[at.group] == maxSameMap || sameSpot[at] {
			rest = append(rest, p)
			continue
		}
		sameGroup[at.group]++
		sameSpot[at] = true
		chosen = append(chosen, p)
	}
	*layer = rest
	return chosen
}

// workers search from many positions at the same time.
type workers struct {
	solver *solver
	each   []*walker
}

func newWorkers(s *solver) *workers {
	w := &workers{solver: s}
	for range runtime.GOMAXPROCS(0) {
		w.each = append(w.each, &walker{solver: s})
	}
	return w
}

// job is a search from a position.
type job struct {
	from *position
	goal goal
}

// goal is where the player wants to get.
type goal struct {
	target    int // Cell of a yam or of the door, or waitTarget.
	opening   opening
	isOpening bool // Whether the goal is to open opening. Then there is no target.
}

// search returns all games with a yam less that can be played from the positions.
func (w *workers) search(layer []*position) []*position {
	var jobs []job
	for _, p := range layer {
		for _, target := range w.solver.plan.targets(&p.view, w.solver.tries) {
			jobs = append(jobs, job{p, goal{target: target}})
		}
	}
	return w.do(jobs)
}

// open returns all games in which one opening more is open.
func (w *workers) open(layer []*position) []*position {
	var jobs []job
	for _, p := range layer {
		for _, o := range w.solver.plan.openings(&p.view, maxOpenings) {
			jobs = append(jobs, job{p, goal{opening: o, isOpening: true}})
		}
	}
	return w.do(jobs)
}

// do runs the jobs. The order of the games doesn't depend on which worker is faster.
func (w *workers) do(jobs []job) []*position {
	found := make([][]*position, len(jobs))
	next := make(chan int)
	var wg sync.WaitGroup
	for _, walk := range w.each {
		wg.Go(func() {
			for i := range next {
				found[i] = walk.walk(jobs[i].from, jobs[i].goal)
			}
		})
	}
	for i := range jobs {
		next <- i
	}
	close(next)
	wg.Wait()
	return slices.Concat(found...)
}

// step is a game in the search for a way to a target.
type step struct {
	game  Game
	last  *press
	cost  float32 // Ticks so far, and the expected ones to the target.
	ticks int
	order int // Of the creation, so that the search is deterministic.
}

type stepQueue []step

func (q stepQueue) Len() int { return len(q) }
func (q stepQueue) Less(i, j int) bool {
	if q[i].cost != q[j].cost {
		return q[i].cost < q[j].cost
	}
	return q[i].order > q[j].order
}
func (q stepQueue) Swap(i, j int) { q[i], q[j] = q[j], q[i] }
func (q *stepQueue) Push(x any)   { *q = append(*q, x.(step)) }
func (q *stepQueue) Pop() any {
	old := *q
	last := old[len(old)-1]
	old[len(old)-1] = step{}
	*q = old[:len(old)-1]
	return last
}

// walker searches a way from one position to one target.
type walker struct {
	solver *solver
	finder finder
	free   []Game // Games that aren't needed anymore.
	queue  stepQueue
	order  int

	goal   goal
	guides map[uint64]*costs // By the hash of the grid.
	seen   map[[3]uint64]bool
	visits map[[2]uint64]int
}

// waitTarget is the target if guards have all the yams that are left.
const waitTarget = -1

func (w *walker) copyOf(g Game) Game {
	if n := len(w.free); n > 0 {
		c := w.free[n-1]
		w.free = w.free[:n-1]
		c.Set(g)
		return c
	}
	return g.Clone()
}

// walk plays from a position until the target is reached, and returns the best games.
func (w *walker) walk(from *position, to goal) []*position {
	w.goal = to
	limit := w.solver.steps
	if to.isOpening {
		limit = min(limit, maxOpeningSteps)
	}
	w.guides = map[uint64]*costs{}
	w.seen = map[[3]uint64]bool{}
	w.visits = map[[2]uint64]int{}
	start := step{game: w.copyOf(from.game), last: from.last}
	w.queue = append(w.queue[:0], start)
	var found []*position
	var v, next View
	for steps := 0; steps < limit && len(w.queue) > 0 && len(found) < maxFound; {
		s := heap.Pop(&w.queue).(step)
		s.game.Look(&v)
		for _, k := range w.moves(&v) {
			steps++
			g := w.copyOf(s.game)
			last := s.last
			wait := 0
			if k == waitKey {
				k, wait = KeyStop, longWait
			}
			pressed := k
			if k == v.WantsMove || k == KeyStop && v.WantsMove == KeyNone {
				pressed = KeyNone // The player does it anyway.
			} else {
				last = &press{before: s.last, key: k, tick: v.Ticks + 1}
			}
			play(g, pressed, wait, &next)
			switch {
			case next.Lost:
				w.free = append(w.free, g)
			case next.Won:
				return append(found, &position{game: g, view: next, last: &press{before: last, tick: next.Ticks}})
			case w.isThere(&from.view, &next):
				p := &position{game: g, view: next, last: last, yams: hashYams(&next.Grid)}
				p.score = next.Ticks + w.solver.plan.rest(&next)
				if w.canGoOn(p) {
					found = append(found, p)
				}
			default:
				w.push(g, &next, last)
			}
		}
		w.free = append(w.free, s.game)
	}
	for _, s := range w.queue {
		w.free = append(w.free, s.game)
	}
	return found
}

// canGoOn reports whether the player can still get away from where they are. It is false in a trap, and if
// the guards are too close.
func (w *walker) canGoOn(p *position) bool {
	const (
		minPlaces = 12
		minTicks  = 60
		maxGames  = 400
	)
	type spot struct {
		player Point
		guards [2]Point
		grid   uint64
	}
	seen, places := map[spot]bool{}, map[Point]bool{}
	open := []Game{w.copyOf(p.game)}
	defer func() { w.free = append(w.free, open...) }()
	var v, next View
	isLate := false
	for i := 0; len(open) > 0 && i < maxGames; i++ {
		// Go on with the last game, because that gets to the end the fastest.
		last := open[len(open)-1]
		open = open[:len(open)-1]
		last.Look(&v)
		for _, k := range w.keys(&v) {
			g := w.copyOf(last)
			play(g, k, 0, &next)
			at := spot{next.Player, next.Guards, hashGrid(&next.Grid)}
			if next.Won {
				w.free = append(w.free, last, g)
				return true
			}
			if next.Lost || seen[at] {
				w.free = append(w.free, g)
				continue
			}
			seen[at] = true
			places[next.Player] = true
			open = append(open, g)
			isLate = isLate || next.Ticks >= p.view.Ticks+minTicks
			if isLate && len(places) >= minPlaces {
				w.free = append(w.free, last)
				return true
			}
		}
		w.free = append(w.free, last)
	}
	return false
}

// play presses a key and waits until the player can start the next move, at least for the given ticks.
func play(g Game, k Key, ticks int, v *View) {
	end := g.Status().Ticks + ticks
	g.Press(k)
	s := g.Status()
	// An even number of ticks is enough, because no move is shorter.
	for !s.Won && !s.Lost && (!s.CanMove || s.Ticks%2 != 0 || s.Ticks < end) {
		g.Press(KeyNone)
		s = g.Status()
	}
	g.Look(v)
}

// isThere reports whether the player is at the target. This isn't the case for other yams on the way.
func (w *walker) isThere(from, v *View) bool {
	switch target := w.goal.target; {
	case w.goal.isOpening:
		return w.goal.opening.isOpen(&v.Grid)
	case target == waitTarget:
		return v.YamsLeft < from.YamsLeft || hashYams(&v.Grid) != 0
	default:
		return v.YamsLeft < from.YamsLeft && v.Grid[target/Height][target%Height] != Yam
	}
}

// push adds a game to the queue, unless the search was already there.
func (w *walker) push(g Game, v *View, last *press) {
	s := step{game: g, last: last, ticks: v.Ticks, order: w.order}
	w.order++
	grid := hashGrid(&v.Grid)
	place := uint64(v.Player.id())
	guards := uint64(v.Guards[0].id())<<16 | uint64(v.Guards[1].id())<<32
	reload := uint64(0)
	if !v.CanShootLeft {
		reload |= 1 << 48
	}
	if !v.CanShootRight {
		reload |= 1 << 49
	}
	holes := hashHoles(v.Holes)
	visit := [2]uint64{place, grid ^ holes}
	limit := maxVisits
	expected := 0
	if !w.goal.isOpening && w.goal.target == waitTarget {
		visit[1] = uint64(v.Ticks / minutePart)
		limit = 2
	} else {
		guide := w.guides[grid]
		if guide == nil {
			guide = new(costs)
			w.guide(guide, &v.Grid)
			w.guides[grid] = guide
		}
		expected = int(guide[place])
		if len(v.Holes) > 0 && !w.goal.isOpening {
			// Perhaps the player has to wait until a hole closes, to walk over it.
			expected = min(expected, w.solver.plan.places[place].touch(w.goal.target)+costClosing, noWay)
		}
	}
	state := [3]uint64{place | reload, grid ^ holes, guards}
	if w.seen[state] || w.visits[visit] == limit || expected == noWay {
		w.free = append(w.free, g)
		return
	}
	w.seen[state] = true
	w.visits[visit]++
	s.cost = float32(v.Ticks) + Greed*float32(expected)
	heap.Push(&w.queue, s)
}

// guide sets c to the costs from each place to the goal.
func (w *walker) guide(c *costs, g *Grid) {
	ways, walks := newWays(g), &w.solver.plan.places
	if !w.goal.isOpening {
		w.finder.to(ways, c, walks, touching(w.goal.target)...)
		return
	}
	// The costs of the shots are different, but the player has to do them all.
	o := w.goal.opening
	s := shaft{row: o.row, min: o.min, max: o.max}
	s.findShootPlaces(g)
	var places []int
	for _, from := range s.shootFrom {
		places = append(places, from.place)
	}
	w.finder.to(ways, c, walks, places...)
	left := 0
	for x := o.min; x <= o.max; x++ {
		if g[x][o.row] == Brick {
			left += costDig
		}
	}
	for i := range c {
		c[i] = min(c[i]+int16(left), noWay)
	}
}

// waitKey is for standing still for longWait ticks.
const waitKey = KeyShootRight + 1

// moves returns the keys that make sense, and waitKey if there is something to wait for.
func (w *walker) moves(v *View) []Key {
	keys := w.keys(v)
	if len(v.Holes) > 0 {
		keys = append(keys, waitKey)
	}
	return keys
}

// keys returns the keys that make sense.
func (w *walker) keys(v *View) []Key {
	keys := make([]Key, 0, 7)
	keys = append(keys, KeyStop)
	g, x, y := &v.Grid, v.Player.X, v.Player.Y
	if v.CanShootLeft && hitsBrick(g, x, y, -1) {
		keys = append(keys, KeyShootLeft)
	}
	if v.CanShootRight && hitsBrick(g, x+1, y, 1) {
		keys = append(keys, KeyShootRight)
	}
	l, r, belowL, belowR := g[x][y], g[x+1][y], g[x][y+1], g[x+1][y+1]
	if !l.isLadder() && !r.isLadder() && !belowL.holds() && !belowR.holds() {
		return keys // The player falls.
	}
	if c := g[x-1][y]; c != Solid && c != Brick {
		keys = append(keys, KeyLeft)
	}
	if c := g[x+2][y]; c != Solid && c != Brick {
		keys = append(keys, KeyRight)
	}
	if l == LadderLeft && r == LadderRight {
		keys = append(keys, KeyUp)
	}
	if belowL == LadderLeft && belowR == LadderRight || !belowL.holds() && !belowR.holds() {
		keys = append(keys, KeyDown)
	}
	return keys
}

// hitsBrick reports whether a bullet from (x, y) makes a hole.
func hitsBrick(g *Grid, x, y, dx int) bool {
	for g[x][y] != Solid && g[x][y] != Brick {
		x += dx
	}
	return g[x][y] == Brick
}

const (
	fnvStart = 14695981039346656037
	fnvPrime = 1099511628211
)

func hashGrid(g *Grid) uint64 {
	h := uint64(fnvStart)
	for x := range g {
		for y := 0; y < Height; y += 8 {
			c := g[x][y : y+8]
			v := uint64(c[0]) | uint64(c[1])<<8 | uint64(c[2])<<16 | uint64(c[3])<<24 |
				uint64(c[4])<<32 | uint64(c[5])<<40 | uint64(c[6])<<48 | uint64(c[7])<<56
			h = (h ^ v) * fnvPrime
			h ^= h >> 32
		}
	}
	return h
}

// hashYams returns a hash of the yams in the map, which is 0 if there are none.
func hashYams(g *Grid) uint64 {
	h := uint64(0)
	for x := range g {
		for y, c := range g[x] {
			if c == Yam {
				v := (uint64(cellID(x, y)) + 1) * 0x9e3779b97f4a7c15
				h += v ^ v>>29
			}
		}
	}
	return h
}

// hashHoles returns a hash of the holes and about how long they are still open.
func hashHoles(holes []Hole) uint64 {
	h := uint64(0)
	for _, o := range holes {
		v := (uint64(o.id())<<16 | uint64(o.Left/longWait) + 1) * 0x9e3779b97f4a7c15
		h += v ^ v>>31
	}
	return h
}
