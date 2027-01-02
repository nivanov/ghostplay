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

import (
	"slices"
	"time"

	gp "github.com/nivanov/ghostplay"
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

// This file has the bot. It plays with the same actions as a player. It searches
// forward on clones of the world with A*: each step holds one move for 6 ticks.
// The clones get their own random numbers, so the bot doesn't know what the
// enemies will do by chance. It plans 2 seconds, plays half a second, and goes
// back to an earlier place if it is stuck.
//
// The estimate for the rest of the way is a distance over the map, found once
// with a generous idea of what a jump can do. It knows walls, dead ends, flues,
// lifts and the right ways of loops. Everything else is found by the search
// with tick and clone, without a rule for any single enemy.

const (
	botStep    = 6  // Ticks for which a move is held.
	botMaxFail = 40 // Times that the bot goes back before it gives up.

	budgetUp     = 5 // Tiles that a jump can gain, in the estimate.
	budgetSpring = 9
	budgetAcross = 8
	budgets      = (budgetSpring + 1) * (budgetAcross + 1)
	farAway      = 1 << 30
)

// botTiers are the sizes of the search. The bot takes a larger one while it
// makes no progress.
var botTiers = [...]struct{ horizon, budget, play int }{
	{20, 2000, 5},
	{35, 5000, 8},
	{60, 12000, 15},
	{90, 30000, 25},
}

// fallKey is a key of the controls without key releases.
type fallKey uint8

const (
	keyNothing fallKey = iota
	keyRight
	keyLeft
	keyDown
	keyRun  // Switches between walking and running.
	keyJump // A held jump.
	keyHop  // A short jump.
	fallKeys
)

// fallPress are the keys of the terminal behind the keys of the fallback.
var fallPress = [fallKeys]gp.KeyboardKey{
	keyRight: gp.KeyRight,
	keyLeft:  gp.KeyLeft,
	keyDown:  gp.KeyDown,
	keyRun:   gp.KeyLoX,
	keyJump:  gp.KeySpace,
	keyHop:   gp.KeyLoC,
}

// botKeys is what the keys of the fallback keep between ticks. It is the control
// of the game itself, so that the bot is held to its limits: a key that is
// pressed again soon counts as a repeat, and run presses the run key once.
type botKeys struct {
	c control
	n int // Ticks that the keys were used.
}

func (k *botKeys) now() time.Time {
	return time.Time{}.Add(time.Hour + time.Duration(k.n)*time.Second/ticksPerSecond)
}

func (k *botKeys) press(key fallKey) {
	if key != keyNothing {
		k.c.press(k.now(), fallPress[key], time.Duration(k.n)*time.Second < ignoreAfter*ticksPerSecond)
	}
}

func (k *botKeys) tick() action {
	k.n++
	return k.c.tick()
}

// botMove is what the bot does in a step: an action that is held, or a key of
// the fallback that is pressed.
type botMove struct {
	act action
	key fallKey
}

var botMoves = []botMove{
	{act: action{dir: 1, run: true}},
	{act: action{dir: 1, run: true, jump: true}},
	{act: action{dir: 1}},
	{act: action{dir: 1, jump: true}},
	{act: action{}},
	{act: action{jump: true}},
	{act: action{dir: -1}},
	{act: action{dir: -1, jump: true}},
	{act: action{dir: -1, run: true}},
	{act: action{duck: true}},
	{act: action{climb: true}},
}

var botFallMoves = func() []botMove {
	m := make([]botMove, 0, fallKeys)
	for k := range fallKeys {
		m = append(m, botMove{key: k})
	}
	return m
}()

// stepEnd is how a step of the bot ended.
type stepEnd uint8

const (
	stepOn   stepEnd = iota
	stepDead         // A life is lost.
	stepGoal         // On the bell rope or at the lever.
)

func endOf(w *world) stepEnd {
	switch w.status {
	case statusDying, statusDead:
		return stepDead
	case statusRope, statusCount, statusLever, statusWon:
		return stepGoal
	}
	return stepOn
}

// runStep holds a move for a step. It appends the actions of the ticks to log
// if log isn't nil.
func runStep(w *world, k *botKeys, m botMove, fallback bool, log *[]action) stepEnd {
	// A held jump key has to be released before it can jump again.
	release := m.act.jump && w.p.prevJump && (w.p.onGround || w.swimming())
	if fallback {
		k.press(m.key)
	}
	for i := range botStep {
		in := m.act
		if fallback {
			in = k.tick()
		}
		if release && i == 0 {
			in.jump = false
		}
		w.tick(in)
		if log != nil {
			*log = append(*log, in)
		}
		if end := endOf(w); end != stepOn {
			return end
		}
	}
	return stepOn
}

// botField is the estimate: for each cell of each area and each budget of a
// jump, the distance to the end in half tiles.
type botField struct {
	areas []fieldArea
	base  []int // First state of each area.
	dist  []int32
}

type fieldArea struct {
	width        int
	open, stand  []bool
	water, sprin []bool
}

func (f *botField) state(area, col, row, up, across int) int {
	return f.base[area] + (row*f.areas[area].width+col)*budgets + up*(budgetAcross+1) + across
}

// landing is the state of arriving in a cell: on the ground the budget is full.
func (f *botField) landing(area, col, row, up, across int) int {
	a := &f.areas[area]
	i := row*a.width + col
	switch {
	case a.sprin[i]:
		up, across = budgetSpring, budgetAcross
	case a.stand[i]:
		up, across = budgetUp, budgetAcross
	case a.water[i]:
		up, across = 0, 0
	}
	return f.state(area, col, row, up, across)
}

// newField builds the estimate from the map. With links it also goes through
// flues, which the bot only does if there is no other way.
func newField(w *world, links bool) *botField {
	f := &botField{}
	total := 0
	for i := range w.areas {
		f.areas = append(f.areas, newFieldArea(&w.areas[i]))
		f.base = append(f.base, total)
		total += f.areas[i].width * rows * budgets
	}

	// The edges, reversed: all states from which a state is reached in one move.
	head := make([]int32, total)
	for i := range head {
		head[i] = -1
	}
	type edge struct {
		from, next int32
		cost       int32
	}
	edges := make([]edge, 0, total)
	add := func(from, to, cost int) {
		edges = append(edges, edge{int32(from), head[to], int32(cost)})
		head[to] = int32(len(edges) - 1)
	}
	for ai := range f.areas {
		a := &f.areas[ai]
		def := w.areas[ai].def
		for row := range rows {
			for col := range a.width {
				i := row*a.width + col
				if !a.open[i] {
					continue
				}
				for up := range budgetSpring + 1 {
					for across := range budgetAcross + 1 {
						from := f.state(ai, col, row, up, across)
						if from != f.landing(ai, col, row, up, across) {
							continue // Not a state that can be entered.
						}
						ground := a.stand[i] || a.sprin[i]
						wet := a.water[i]
						for _, d := range [2]int{-1, 1} {
							c := col + d
							if c < 0 || c >= a.width || !a.open[row*a.width+c] || !ground && !wet && across == 0 {
								continue
							}
							add(from, f.landing(ai, c, row, up, max(across-1, 0)), 2)
						}
						if row > 0 && a.open[i-a.width] && (wet || up > 0) {
							if wet && !a.water[i-a.width] {
								// Out of a pool with the speed of a standing jump.
								add(from, f.landing(ai, col, row-1, budgetUp-1, budgetAcross), 1)
							} else {
								add(from, f.landing(ai, col, row-1, max(up-1, 0), across), 1)
							}
						}
						if row < rows-1 && a.open[i+a.width] {
							u, x := 0, across
							if ground {
								x = budgetAcross
							}
							add(from, f.landing(ai, col, row+1, u, x), 1)
						}
						if !links {
							continue
						}
						for _, l := range def.links {
							arrive := func() {
								to := &f.areas[l.area]
								c := min(max(l.arrive, 0), to.width-1)
								r := 0
								for y := range rows {
									if w.areas[l.area].tileAt(c, y) == tileRimLeft {
										r = max(y-1, 0)
										break
									}
								}
								add(from, f.landing(l.area, c, r, 0, budgetAcross), 4)
							}
							switch {
							case l.kind == linkFlue && l.lying:
								if ground && col == l.at.col-1 && row == l.at.row+1 {
									arrive()
								}
							case l.kind == linkFlue:
								if ground && (col == l.at.col || col == l.at.col+1) && row == l.at.row-1 {
									arrive()
								}
							case l.kind == linkBack && row == rows-1:
								arrive()
							}
						}
					}
				}
			}
		}
	}

	// Dijkstra from the rope and the lever, with buckets: a move costs 1 to 4.
	f.dist = make([]int32, total)
	for i := range f.dist {
		f.dist[i] = farAway
	}
	var buckets [8][]int32
	open := 0
	push := func(s int32, d int32) {
		f.dist[s] = d
		buckets[d%8] = append(buckets[d%8], s)
		open++
	}
	for ai := range f.areas {
		for i, t := range w.areas[ai].tiles {
			if t != tileRope && t != tileLever {
				continue
			}
			for b := range budgets {
				push(int32(f.base[ai]+i*budgets+b), 0)
			}
		}
	}
	for d := int32(0); open > 0; d++ {
		k := d % 8
		for i := 0; i < len(buckets[k]); i++ {
			s := buckets[k][i]
			open--
			if f.dist[s] != d {
				continue
			}
			for e := head[s]; e >= 0; e = edges[e].next {
				if n := d + edges[e].cost; n < f.dist[edges[e].from] {
					push(edges[e].from, n)
				}
			}
		}
		buckets[k] = buckets[k][:0]
	}
	return f
}

func newFieldArea(src *area) fieldArea {
	def := src.def
	n := def.width * rows
	a := fieldArea{width: def.width, open: make([]bool, n), stand: make([]bool, n),
		water: make([]bool, n), sprin: make([]bool, n)}
	for row := range rows {
		for col := range def.width {
			i := row*def.width + col
			t := src.tileAt(col, row)
			a.open[i] = !t.solid() && t != tileBronze
			a.water[i] = def.kind == kindWater
			below := src.tileAt(col, row+1)
			a.stand[i] = a.open[i] && row < rows-1 && below.solid()
			a.sprin[i] = a.open[i] && below == tileSpring
		}
	}
	mark := func(m []bool, col, row int) {
		if col >= 0 && col < def.width && row >= 0 && row < rows {
			m[row*def.width+col] = true
		}
	}
	for _, water := range def.waters {
		for col := water.from; col <= water.to; col++ {
			for row := water.row; row < rows; row++ {
				mark(a.water, col, row)
			}
		}
	}
	// Where a lift goes, one can stand.
	for _, l := range def.lifts {
		ride := func(at point, cols, top, bottom int) {
			for col := at.col; col < at.col+l.width+cols; col++ {
				for row := top; row <= bottom; row++ {
					mark(a.stand, col, row-1)
				}
			}
		}
		r, d := l.at.row, l.distance
		switch l.kind {
		case liftVertical:
			ride(l.at, 0, min(r, r+d), max(r, r+d))
		case liftHorizontal:
			ride(point{l.at.col + min(d, 0), r}, abs(d), r, r)
		case liftUp, liftDown:
			ride(l.at, 0, 0, rows-1)
		case liftFalling:
			ride(l.at, 0, r, r)
		case liftPair:
			ride(l.at, 0, l.top+1, rows-1)
			ride(l.other, 0, l.top+1, rows-1)
		}
	}
	// Kettles fly from a mortar and are steps.
	for i, t := range src.tiles {
		if t != tileMortar {
			continue
		}
		for col := i%def.width - 16; col <= i%def.width+16; col++ {
			if row := i/def.width - 1; row >= 0 && col >= 0 && col < def.width && a.open[row*def.width+col] {
				mark(a.stand, col, row)
			}
		}
	}
	// A wrong way of a loop is closed: it only leads back.
	for _, l := range def.loops {
		way := l.ways[l.right]
		for row := range rows {
			if row < way[0] || row > way[1] {
				a.open[row*def.width+l.check] = false
			}
		}
	}
	return a
}

// cellOf returns the cell of the player, inside of the area.
func cellOf(w *world) (col, row int) {
	col = min(max(w.p.midX()>>16, 0), w.here().def.width-1)
	row = min(max((w.p.y-1)>>16, 0), rows-1)
	return col, row
}

// ticksLeft estimates the ticks to the end of the level. ok is false if the
// map shows no way from here.
func (f *botField) ticksLeft(w *world) (ticks int, ok bool) {
	col, row := cellOf(w)
	a := &f.areas[w.cur]
	i := row*a.width + col
	up, across := 0, budgetAcross
	switch {
	case w.p.onGround:
		up = budgetUp
	case w.p.vy < 0:
		up = 3
	}
	s := f.landing(w.cur, col, row, up, across)
	d := int(f.dist[s])
	speed := runSpeed
	if a.water[i] {
		speed = swimSpeed
	}
	if d >= farAway {
		return (1000*tileSize + (a.width-col)*tileSize) / runSpeed, false
	}
	// The part of the tile that is done already, toward the best neighbor.
	subs := d * tileSize / 2
	dx := w.p.midX() - col*tileSize - tileSize/2
	dy := row*tileSize + tileSize - w.p.y
	best, part := int32(d), 0
	try := func(c, r, u, x, done int) {
		if c < 0 || c >= a.width || r < 0 || r >= rows || !a.open[r*a.width+c] {
			return
		}
		if n := f.dist[f.landing(w.cur, c, r, u, x)]; n < best {
			best, part = n, done
		}
	}
	try(col+1, row, up, across-1, dx)
	try(col-1, row, up, across-1, -dx)
	if up > 0 || a.water[i] {
		try(col, row-1, max(up-1, 0), across, dy/2)
	}
	try(col, row+1, 0, across, -dy/2)
	return max(subs-part, 0) / speed, true
}

// botNode is a state of the search.
type botNode struct {
	w      *world // nil after it was expanded.
	keys   botKeys
	parent int32
	move   uint8
	depth  int32
	g, h   int32 // Ticks so far and ticks left.
	alive  bool  // A move from here does not lose a life at once.
	open   bool
}

// botCheck is a place that the bot can go back to.
type botCheck struct {
	w         world
	keys      botKeys
	actions   int
	area      int
	col, row  int
	estimated int
}

type bot struct {
	w        *world
	keys     botKeys
	fallback bool
	rng      rng
	field    *botField

	nodes  []botNode
	heap   []int32
	seen   map[uint64]struct{}
	free   []*world
	path   []uint8
	visits map[int]int
	checks []botCheck

	actions []action
	plans   int
}

// botResult is the outcome of a run of the bot.
type botResult struct {
	won bool
	// dead is true if every way from the start loses a life. Without won and
	// dead the bot is stuck.
	dead    bool
	actions []action // The way to the end, or to the furthest place.
	col     int      // The furthest column in the map.
	stuck   point    // Where the bot was when it gave up.
	area    string   // The area of stuck.
	plans   int
}

// newBot returns a bot that plays w on. fallback limits it to the keys of the
// controls without key releases. The seed is for its clones.
func newBot(w *world, seed uint64, fallback bool) *bot {
	b := &bot{w: w, fallback: fallback, rng: rng{seed ^ 0x5851f42d4c957f2d},
		seen: map[uint64]struct{}{}, visits: map[int]int{}}
	b.field = newField(w, false)
	if _, ok := b.field.ticksLeft(w); !ok {
		b.field = newField(w, true)
	}
	return b
}

// The distance map closes wrong doors. A search that starts inside a
// wrong corridor may have scrolled past the last turn. In that case
// aim for the reset, then plan from the entrance again.
func (b *bot) ticksLeft(w *world) (int, bool) {
	a := w.here()
	for i, l := range a.def.loops {
		// On short approaches the player may still be able to change
		// corridors. Keep the normal estimate for a turn back.
		if l.check-l.from <= viewTiles {
			continue
		}
		stage := a.loops[i]
		if stage == loopWrong || stage == loopInside && w.scroll >= l.from*tileSize && wayOf(l.ways, (w.p.y-1)>>16) != l.right {
			return (1000*tileSize + l.to*tileSize - w.p.midX()) / runSpeed, true
		}
	}
	return b.field.ticksLeft(w)
}

func (b *bot) moves() []botMove {
	if b.fallback {
		return botFallMoves
	}
	return botMoves
}

// useful reports whether a move can differ from the others in this state.
func (b *bot) useful(w *world, m botMove) bool {
	switch {
	case m.act.duck:
		t := w.here().tileAt(w.p.midX()>>16, w.p.y>>16)
		return w.ps.form != formSmall || t == tileRimLeft || t == tileRimRight
	case m.act.climb:
		return w.status == statusVine || slices.Contains(w.here().tiles, tileVine)
	}
	return true
}

func (b *bot) take() *world {
	if n := len(b.free); n > 0 {
		w := b.free[n-1]
		b.free = b.free[:n-1]
		return w
	}
	return &world{}
}

func (b *bot) penalty(w *world) int {
	if len(b.visits) == 0 {
		return 0
	}
	col, row := cellOf(w)
	return 10 * b.visits[visitKey(w.cur, col, row)]
}

func visitKey(area, col, row int) int { return (col*rows+row)<<4 | area }

// key puts states that are nearly the same together.
func (b *bot) key(w *world, k botKeys) uint64 {
	h := uint64(1469598103934665603)
	mix := func(v int) { h = (h ^ uint64(v)) * 1099511628211 }
	bit := func(v bool) int {
		if v {
			return 1
		}
		return 0
	}
	p := &w.p
	mix(p.x / (4 * unit))
	mix(p.y / (4 * unit))
	mix(p.vx / 512)
	mix(p.vy / 2048)
	mix(bit(p.prevJump) | bit(p.onGround)<<1 | bit(p.runKeep > 0)<<2 | bit(p.ducking)<<3 | p.jump<<4 |
		int(w.ps.form)<<6 | int(w.status)<<8 | w.cur<<12 | p.lift<<16 | bit(p.early > 0)<<24 | bit(p.late > 0)<<25)
	mix(w.wait)
	mix(w.freeze)
	if b.fallback {
		c := &k.c
		mix(c.dir + 2 | bit(c.running)<<3 | bit(c.duck)<<4 | bit(c.jumpGap)<<5 | c.runPulse<<6 |
			(c.jumpLeft+botStep-1)/botStep<<8)
		// While the last key can still count as repeated, it is part of the state.
		now := k.now()
		if now.Sub(c.lastAt) < repeatGap || !c.repeated && now.Sub(c.pressedAt) <= firstRepeat {
			mix(int(c.last)<<8 | int(now.Sub(c.pressedAt)/(botStep*time.Second/ticksPerSecond))<<1 | bit(c.repeated))
		}
	}
	a := w.here()
	alive, near := 0, false
	for i := range a.enemies {
		e := &a.enemies[i]
		if !e.alive() {
			continue
		}
		alive++
		if abs(e.x-p.x) < 7*tileSize {
			near = true
			mix(e.x / (8 * unit))
			mix(e.y / (8 * unit))
			mix(int(e.state) | e.dir<<4)
		}
	}
	mix(alive)
	for i := range a.lifts {
		if l := &a.lifts[i]; abs(l.x-p.x) < 10*tileSize {
			near = true
			mix(l.x / (4 * unit))
			mix(l.y / (4 * unit))
			mix(bit(l.gone))
		}
	}
	for i := range a.shots {
		if s := &a.shots[i]; abs(s.x-p.x) < 7*tileSize {
			near = true
			mix(s.x / (8 * unit))
			mix(s.y / (8 * unit))
		}
	}
	// Near things that move, the same place at another time is another state,
	// so that the bot can wait.
	if near || w.status != statusPlay {
		mix(w.ticks / (3 * botStep))
	}
	return h
}

// The open states are a binary heap: the lowest estimate of the whole way
// first, and of equal ones the deepest.
func (b *bot) less(i, j int32) bool {
	x, y := &b.nodes[i], &b.nodes[j]
	fx, fy := 2*x.g+3*x.h, 2*y.g+3*y.h
	return fx < fy || fx == fy && x.depth > y.depth
}

func (b *bot) push(n int32) {
	b.heap = append(b.heap, n)
	for i := len(b.heap) - 1; i > 0; {
		up := (i - 1) / 2
		if !b.less(b.heap[i], b.heap[up]) {
			break
		}
		b.heap[i], b.heap[up] = b.heap[up], b.heap[i]
		i = up
	}
}

func (b *bot) pop() int32 {
	h := b.heap
	top, last := h[0], len(h)-1
	h[0] = h[last]
	h = h[:last]
	for i := 0; ; {
		c := 2*i + 1
		if c >= len(h) {
			break
		}
		if c+1 < len(h) && b.less(h[c+1], h[c]) {
			c++
		}
		if !b.less(h[c], h[i]) {
			break
		}
		h[i], h[c] = h[c], h[i]
		i = c
	}
	b.heap = h
	return top
}

// plan searches from the world of the bot. It returns the moves of the best
// way, and stepGoal if the way ends on the rope or at the lever, stepDead if
// every way loses a life.
func (b *bot) plan(horizon, budget, play int) stepEnd {
	b.plans++
	for i := range b.nodes {
		if w := b.nodes[i].w; w != nil {
			b.free = append(b.free, w)
		}
	}
	b.nodes, b.heap, b.path = b.nodes[:0], b.heap[:0], b.path[:0]
	clear(b.seen)
	root := b.take()
	b.w.copyInto(root)
	root.rng = rng{b.rng.next()}
	h, _ := b.ticksLeft(root)
	b.nodes = append(b.nodes, botNode{w: root, keys: b.keys, parent: -1, h: int32(h), open: true})
	b.push(0)
	moves := b.moves()
	// rest is true once the player is seen with something that holds them.
	rest := root.held()
	scratch := b.take()
	defer func() { b.free = append(b.free, scratch) }()
	for expanded := 0; len(b.heap) > 0 && expanded < budget; expanded++ {
		n := b.pop()
		node := b.nodes[n]
		b.nodes[n].open = false
		if int(node.depth) >= horizon {
			b.trace(n)
			return stepOn
		}
		alive := false
		for mi, m := range moves {
			if !b.useful(node.w, m) {
				continue
			}
			node.w.copyInto(scratch)
			keys := node.keys
			end := runStep(scratch, &keys, m, b.fallback, nil)
			if end == stepDead {
				continue
			}
			alive = true
			if end == stepGoal {
				b.trace(n)
				b.path = append(b.path, uint8(mi))
				return stepGoal
			}
			rest = rest || scratch.held()
			key := b.key(scratch, keys)
			if _, ok := b.seen[key]; ok {
				continue
			}
			b.seen[key] = struct{}{}
			g := node.g + botStep
			if scratch.ps.form < node.w.ps.form {
				g += 300
			}
			left, known := b.ticksLeft(scratch)
			if !known && !scratch.p.onGround {
				left += 500 // Falling to where no way is left.
			}
			left += b.penalty(scratch)
			b.nodes = append(b.nodes, botNode{w: scratch, keys: keys, parent: n, move: uint8(mi),
				depth: node.depth + 1, g: g, h: int32(left), open: true})
			b.push(int32(len(b.nodes) - 1))
			scratch = b.take()
		}
		b.nodes[n].alive = alive
		b.nodes[n].w = nil
		b.free = append(b.free, node.w)
	}
	// Everything was searched and the player never came to rest: this is a fall
	// that only takes longer than a step.
	if len(b.heap) == 0 && !rest {
		return stepDead
	}
	// The horizon was not reached: take the state that is nearest to the end and
	// has a way on.
	deepest := int32(0)
	for i := range b.nodes {
		if x := &b.nodes[i]; x.open || x.alive {
			deepest = max(deepest, x.depth)
		}
	}
	best := int32(-1)
	for i := range b.nodes {
		x := &b.nodes[i]
		if !(x.open || x.alive) || x.depth < min(deepest, int32(play)) || x.depth == 0 {
			continue
		}
		if best < 0 || x.h < b.nodes[best].h || x.h == b.nodes[best].h && x.g < b.nodes[best].g {
			best = int32(i)
		}
	}
	if best < 0 {
		return stepDead
	}
	b.trace(best)
	return stepOn
}

// held reports whether the player stands, swims or climbs.
func (w *world) held() bool {
	return w.p.onGround || w.status != statusPlay || w.swimming()
}

// trace writes the moves to a state into path.
func (b *bot) trace(n int32) {
	for ; b.nodes[n].parent >= 0; n = b.nodes[n].parent {
		b.path = append(b.path, b.nodes[n].move)
	}
	slices.Reverse(b.path)
}

func (b *bot) check(estimate int) {
	col, row := cellOf(b.w)
	n := len(b.checks)
	if n < cap(b.checks) {
		b.checks = b.checks[:n+1]
	} else {
		b.checks = append(b.checks, botCheck{})
	}
	c := &b.checks[n]
	b.w.copyInto(&c.w)
	c.keys, c.actions, c.area, c.col, c.row, c.estimated = b.keys, len(b.actions), b.w.cur, col, row, estimate
}

// back goes to an earlier check and makes the places after it less welcome.
func (b *bot) back(steps int) {
	n := max(len(b.checks)-1-steps, 0)
	for _, c := range b.checks[n:] {
		b.visits[visitKey(c.area, c.col, c.row)]++
	}
	b.checks = b.checks[:n+1]
	c := &b.checks[n]
	c.w.copyInto(b.w)
	b.keys, b.actions = c.keys, b.actions[:c.actions]
}

// run plays on until the level is won, no way is left, the bot gives up or it
// has made maxPlans plans. It changes the world of the bot.
func (b *bot) run(maxPlans int) botResult {
	var r botResult
	if b.w.status == statusPlay {
		r.col = b.w.p.midX() >> 16
	}
	var furthest []action
	least, _ := b.ticksLeft(b.w)
	stall, tier, fails := 0, 0, 0
	b.checks = b.checks[:0]
	b.check(least)
	stuckAt := func() {
		col, row := cellOf(b.w)
		r.stuck, r.area = point{col, row}, b.w.here().def.name
	}
	// goBack returns false if the bot gives up.
	goBack := func() bool {
		stuckAt()
		if fails++; fails > botMaxFail {
			return false
		}
		b.back(1 << min((fails-1)%7, 6))
		tier = min(max(tier, 1+fails/8), len(botTiers)-1)
		stall = 0
		return true
	}
	deadAtStart := 0
	for b.plans < maxPlans {
		t := botTiers[tier]
		end := b.plan(t.horizon, t.budget, t.play)
		if end == stepDead {
			if len(b.checks) == 1 {
				// Try again with larger searches before this is called a trap.
				if deadAtStart++; deadAtStart >= len(botTiers) {
					stuckAt()
					r.dead = true
					break
				}
				tier = min(tier+1, len(botTiers)-1)
				continue
			}
			if !goBack() {
				break
			}
			continue
		}
		path := b.path
		if end != stepGoal {
			path = path[:min(len(path), t.play)]
		}
		got := stepOn
		for _, mi := range path {
			got = runStep(b.w, &b.keys, b.moves()[mi], b.fallback, &b.actions)
			if b.w.cur == 0 && got != stepDead && b.w.p.midX()>>16 > r.col {
				r.col = b.w.p.midX() >> 16
				furthest = append(furthest[:0], b.actions...)
			}
			if got != stepOn {
				break
			}
		}
		if got == stepGoal {
			for i := 0; i < 5000 && b.w.status != statusWon; i++ {
				b.w.tick(action{})
				b.actions = append(b.actions, action{})
			}
			r.won = b.w.status == statusWon
			break
		}
		if got == stepDead || len(path) == 0 {
			if !goBack() {
				break
			}
			continue
		}
		left, _ := b.ticksLeft(b.w)
		b.check(left)
		b.visitMore(left, least)
		if left < least-6 {
			least, stall, tier = left, 0, 0
		} else if stall++; stall >= 6 {
			stall = 0
			if tier < len(botTiers)-1 {
				tier++
			} else if !goBack() {
				break
			}
		}
	}
	if !r.won && !r.dead && b.plans >= maxPlans {
		stuckAt()
	}
	r.plans = b.plans
	r.actions = b.actions
	if !r.won {
		r.actions = furthest
	}
	return r
}

// visitMore marks the place of the player while there is no progress, so that
// the search looks elsewhere.
func (b *bot) visitMore(left, least int) {
	if left >= least {
		col, row := cellOf(b.w)
		b.visits[visitKey(b.w.cur, col, row)]++
	}
}

// The worse bot decides rarely, looks a short way ahead and makes mistakes. It
// is the measure of how hard a level is.
const (
	worseStep    = 15
	worseAhead   = 45
	worseMistake = 20 // One step in this many is random.
)

// worseGame plays a level with the worse bot until it is won or all lives are
// lost. It returns the places where lives were lost.
func worseGame(lv *level, quest int, seed uint64) (lost []lostLife, won bool) {
	r := rng{seed}
	ps := newPlayerState()
	var field *botField
	scratch := &world{}
	for ps.lives > 0 {
		w := newWorld(lv, r.next(), ps, quest)
		if field == nil {
			b := newBot(w, seed, false)
			field = b.field
		}
		chosen := action{}
		for tick := 0; endOf(w) == stepOn; tick++ {
			if tick%worseStep == 0 {
				chosen = worseChoice(w, scratch, field, &r)
			}
			w.tick(repress(w, chosen, tick%worseStep == 0))
		}
		if endOf(w) == stepGoal {
			return lost, true
		}
		col, _ := cellOf(w)
		lost = append(lost, lostLife{w.cur, col})
		ps = w.ps
	}
	return lost, false
}

// lostLife is the area and the column where the worse bot lost a life.
type lostLife struct{ area, col int }

// repress releases a held jump key at the start of a decision, so that it can
// jump again.
func repress(w *world, in action, first bool) action {
	if first && w.p.prevJump && (w.p.onGround || w.swimming()) {
		in.jump = false
	}
	return in
}

func worseChoice(w, scratch *world, field *botField, r *rng) action {
	if r.between(1, worseMistake) == 1 {
		return botMoves[r.between(0, len(botMoves)-1)].act
	}
	seed := r.next()
	best, bestScore := action{}, farAway*2
	for _, m := range botMoves {
		w.copyInto(scratch)
		scratch.rng = rng{seed}
		score := 0
		for t := range worseAhead {
			scratch.tick(repress(scratch, m.act, t == 0))
			if end := endOf(scratch); end != stepOn {
				if end == stepGoal {
					score = -farAway
				} else {
					score = farAway
				}
				break
			}
		}
		if score == 0 {
			score, _ = field.ticksLeft(scratch)
		}
		if score < bestScore {
			best, bestScore = m.act, score
		}
	}
	return best
}
