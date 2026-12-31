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
	"cmp"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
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

var (
	searchWins = flag.Bool("search", false, "let the bot play all wins again and record them")
	onlyWin    = flag.String("win", "", "only search for wins whose name contains this")
)

// bot plays a world. It looks ahead with copies of the world, which go on in the same way as the original, and
// only does what it has seen to end well.
type bot struct {
	w    *world
	log  []move
	pool []*world
}

// node is a place to which the player can get, with the world at that time.
type node struct {
	w      *world
	parent *node
	do     []move // From the parent to here.
}

func (b *bot) copyOf(w *world) *world {
	if len(b.pool) == 0 {
		return w.clone()
	}
	c := b.pool[len(b.pool)-1]
	b.pool = b.pool[:len(b.pool)-1]
	events := c.events[:0]
	*c = *w
	c.events = events
	return c
}

func (b *bot) free(nodes []*node, keep *node) {
	used := map[*node]bool{}
	for n := keep; n != nil; n = n.parent {
		used[n] = true
	}
	for _, n := range nodes {
		if n.w != nil && !used[n] {
			b.pool = append(b.pool, n.w)
			n.w = nil
		}
	}
}

func (n *node) moves() []move {
	var parts [][]move
	for ; n != nil; n = n.parent {
		parts = append(parts, n.do)
	}
	slices.Reverse(parts)
	return slices.Concat(parts...)
}

func isLost(w *world) bool { return w.isDying() }

// try plays from n to the center of the next tile in a direction, or waits there. It returns nil if the way is
// blocked or the player dies.
func (b *bot) try(n *node, d direction) *node {
	if d != dirNone && !n.w.canMove(d) {
		return nil
	}
	w := b.copyOf(n.w)
	c := &node{w: w, parent: n}
	start := w.cellOf(w.player.place)
	for i := range 48 {
		w.tick(move{dir: d})
		c.do = append(c.do, move{dir: d})
		if isLost(w) {
			b.pool = append(b.pool, w)
			return nil
		}
		if w.state == stateWon {
			return c
		}
		p := &w.player
		if d == dirNone && i == 11 || d != dirNone && w.cellOf(p.place) != start && p.isCenter() {
			return c
		}
	}
	b.pool = append(b.pool, w)
	return nil
}

// search returns all places to which the player can get in a time, the closest ones first. It ends early when
// stop returns true for the last one.
func (b *bot) search(start *node, ticks int, stop func(*node) bool) []*node {
	type key struct{ cell, time int }
	seen := map[key]bool{}
	nodes := []*node{start}
	end := start.w.n + ticks
	for i := 0; i < len(nodes); i++ {
		n := nodes[i]
		if n.w.n >= end || n.w.state != statePlaying {
			continue
		}
		for d := dirNone; d <= dirDown; d++ {
			c := b.try(n, d)
			if c == nil {
				continue
			}
			k := key{c.w.cellOf(c.w.player.place), c.w.n / 12}
			if seen[k] && c.w.state != stateWon {
				b.pool = append(b.pool, c.w)
				continue
			}
			seen[k] = true
			nodes = append(nodes, c)
			if stop != nil && stop(c) {
				return nodes
			}
		}
	}
	return nodes
}

// isQuiet reports whether nothing burns or will explode by itself.
func isQuiet(w *world) bool {
	if w.numBlasts > 0 {
		return false
	}
	for i := range w.bombs {
		if s := w.bombs[i].state; s == bombLit || s != bombNone && (!w.powers.Detonator || w.bombs[i].slag) {
			return false
		}
	}
	for i := range w.w * w.h {
		if w.flames[i] > 0 || w.isOnFire(i) || w.isStruck(i) || w.extras.aim[i] > 0 {
			return false
		}
	}
	return true
}

func hasBomb(w *world) bool {
	return slices.ContainsFunc(w.bombs[:], func(b bomb) bool { return b.state == bombLies && !b.slag })
}

// survive looks for a way until everything has exploded. With the Detonator, the player also chooses when.
func (b *bot) survive(n *node) (*node, []*node) {
	var found *node
	var all []*node
	if n.w.powers.Detonator && hasBomb(n.w) {
		best := -1e9
		near := b.search(n, 110, nil)
		all = append(all, near...)
		tries := 0
		for _, m := range near {
			if tries > 24 || m.w.state != statePlaying {
				break
			}
			c := &node{w: b.copyOf(m.w), parent: m, do: []move{{detonate: true}}}
			all = append(all, c)
			c.w.tick(c.do[0])
			var end *node
			more := b.search(c, 90, func(q *node) bool {
				if q.w.state == stateWon || isQuiet(q.w) {
					end = q
				}
				return end != nil
			})
			all = append(all, more...)
			if end != nil {
				tries++
				if v := b.value(end.w) - float64(end.w.n-n.w.n)/60; v > best {
					best, found = v, end
				}
			}
		}
		return found, all
	}
	all = b.search(n, 260, func(q *node) bool {
		if q.w.state == stateWon || isQuiet(q.w) {
			found = q
		}
		return found != nil
	})
	return found, all
}

// field returns how far each tile is from the closest target. Bricks are far.
func field(w *world) []int {
	const far = 1 << 20
	dist := make([]int, maxCells)
	var queue []int
	for i := range dist {
		dist[i] = far
	}
	add := func(cell int) { dist[cell] = 0; queue = append(queue, cell) }
	switch {
	case w.kind == kindBoss:
		add(w.cellOf(w.extras.boss.place))
	case w.numLiving() > 0:
		for i := range w.enemies {
			if e := &w.enemies[i]; e.isLiving() {
				add(w.cellOf(e.place))
			}
		}
	default:
		if i := slices.Index(w.tiles[:], tileExit); i >= 0 {
			add(i)
			break
		}
		for i := range w.w * w.h {
			if w.tiles[i] == tileBrick || w.tiles[i] == tileExitBrick {
				add(i)
			}
		}
	}
	for len(queue) > 0 { // The costs are small, so this ends soon.
		c := queue[0]
		queue = queue[1:]
		for d := dirRight; d <= dirDown; d++ {
			n := w.next(c, d)
			if w.isSolid(n) {
				continue
			}
			cost := 1
			if w.tiles[n] == tileBrick || w.tiles[n] == tileExitBrick || w.tiles[n] == tilePowerBrick {
				cost = 6
				if w.powers.WallPass {
					cost = 1
				}
			}
			if v := dist[c] + cost; v < dist[n] {
				dist[n] = v
				queue = append(queue, n)
			}
		}
	}
	return dist
}

// value is how good a world is for the player.
func (b *bot) value(w *world) float64 {
	if w.state == stateWon {
		return 1e6
	}
	if w.kind == kindBoss {
		v := -300 * float64(w.extras.boss.health)
		dist := field(w)[w.cellOf(w.player.place)]
		v -= 2 * float64(abs(dist-4))
		v += 20 * float64(w.powers.Bombs+w.powers.Flame)
		return v
	}
	v := -120 * float64(w.numLiving())
	bricks := 0
	hasExit := false
	for i := range w.w * w.h {
		switch w.tiles[i] {
		case tileBrick:
			bricks++
		case tileExit:
			hasExit = true
		}
	}
	if hasExit {
		v += 80 - 0.5*float64(bricks)
	} else {
		v -= 4 * float64(bricks)
	}
	return v - 1.5*float64(field(w)[w.cellOf(w.player.place)])
}

// promise estimates how useful a bomb is on a tile, before it is simulated.
func promise(w *world, cell int) float64 {
	if !w.isPlain(cell) || w.bombsLeft() == 0 {
		return 0
	}
	v := 0.0
	for d := dirRight; d <= dirDown; d++ {
		for i, c := 0, cell; i < w.powers.Flame; i++ {
			c = w.next(c, d)
			if t := w.tiles[c]; t != tileFloor {
				if t == tileBrick && w.burning[c] == 0 || t == tileExitBrick || t == tilePowerBrick {
					v++
				}
				if t == tileExit || t == tilePower {
					v -= 5
				}
				break
			}
		}
	}
	x, y := w.xy(cell)
	for i := range w.enemies {
		if e := &w.enemies[i]; e.isLiving() {
			dist := abs(e.x-x) + abs(e.y-y)
			v += 6 / float64(1+dist)
			if (e.x == x || e.y == y) && dist <= w.powers.Flame+2 {
				v += 2
			}
		}
	}
	if w.kind == kindBoss {
		b := &w.extras.boss
		dx, dy := abs(b.x-x), abs(b.y-y)
		v += 12 / float64(1+max(dx+dy-2, 0))
	}
	return max(v, 0.01)
}

// plan returns the best moves from here.
func (b *bot) plan(depth int) []move {
	start := &node{w: b.copyOf(b.w)}
	reach := b.search(start, 60*depth, nil)
	now := b.value(b.w)
	var best []move
	bestRate := -1e9
	offer := func(n *node, scale float64) {
		t := float64(n.w.n - start.w.n)
		rate := (b.value(n.w) - now) / (t + 20) * scale
		if rate > bestRate {
			best, bestRate = n.moves(), rate
		}
	}
	type candidate struct {
		n *node
		v float64
	}
	var cs []candidate
	seen := map[int]bool{}
	for _, n := range reach {
		cell := n.w.cellOf(n.w.player.place)
		if n.w.state == stateWon {
			moves := n.moves()
			b.free(reach, nil)
			return moves
		}
		if n.w.state != statePlaying {
			continue
		}
		if v := promise(n.w, cell); v > 0 && (!seen[cell] || b.w.kind == kindBoss) {
			seen[cell] = true
			cs = append(cs, candidate{n, v / float64(n.w.n-start.w.n+120)})
		}
	}
	slices.SortStableFunc(cs, func(x, y candidate) int { return cmp.Compare(y.v, x.v) })
	num := 8 * depth
	if b.w.kind == kindBoss {
		num = 30 * depth
	}
	for _, c := range cs[:min(len(cs), num)] {
		n := &node{w: b.copyOf(c.n.w), parent: c.n, do: []move{{bomb: true}}}
		n.w.tick(n.do[0])
		if isLost(n.w) {
			b.pool = append(b.pool, n.w)
			continue
		}
		end, all := b.survive(n)
		if end != nil {
			offer(end, 1)
		}
		b.free(all, nil)
		if n.w != nil {
			b.pool = append(b.pool, n.w)
		}
	}
	// To walk is only good if the place is safe later too.
	walks := slices.Clone(reach)
	slices.SortStableFunc(walks, func(x, y *node) int { return cmp.Compare(b.value(y.w), b.value(x.w)) })
	for _, n := range walks[:min(len(walks), 6)] {
		if n == start {
			continue
		}
		end, all := b.survive(&node{w: b.copyOf(n.w), parent: n})
		if end != nil {
			offer(end, 0.8)
		}
		b.free(all, nil)
	}
	if best == nil && len(reach) > 1 { // Live as long as possible.
		best = reach[len(reach)-1].moves()
	}
	b.free(reach, nil)
	return best
}

// play plays until the world is over.
func (b *bot) play() bool {
	stuck, last := 0, -1e9
	for b.w.state == statePlaying && b.w.n < 60*ticksPerSecond*10 {
		if b.w.isDying() {
			b.do(move{})
			continue
		}
		moves := b.plan(2 + min(stuck, 4))
		if len(moves) == 0 {
			moves = []move{{}}
		}
		for _, m := range moves {
			b.do(m)
		}
		if v := b.value(b.w); v > last+0.5 {
			stuck, last = 0, v
		} else if stuck++; stuck > 6 {
			last = v
		}
	}
	return b.w.state == stateWon
}

func (b *bot) do(m move) {
	if b.w.state == statePlaying {
		b.log = append(b.log, m)
		b.w.tick(m)
	}
}

// winCase is a world that the bot has to win.
type winCase struct {
	r     *rules
	leg   leg
	stage int
	seed  uint64
}

func (c winCase) String() string {
	kind := "stage"
	if c.leg == legBoss {
		kind = "boss"
	}
	return fmt.Sprintf("%s-%s-%02d-%d", strings.ToLower(c.r.name), kind, c.stage, c.seed)
}

func (c winCase) round() round {
	r := newRound(c.r, c.stage, powersAt(c.r, c.stage))
	if c.leg == legBoss {
		r.leg = legBoss
		r.powers = startPowers()
		r.powers.Bombs, r.powers.Flame = bossMinBombs, bossMinFlame
	}
	return r
}

func winCases() []winCase {
	var cs []winCase
	for seed := range uint64(3) {
		for _, r := range []*rules{classicRules, normalRules} {
			for _, s := range []int{1, 5, 11, 21, 31, 41, 50} {
				cs = append(cs, winCase{r, legStage, s, seed + 1})
			}
		}
		for s := 10; s <= numStages; s += 10 {
			cs = append(cs, winCase{normalRules, legBoss, s, seed + 1})
		}
	}
	return cs
}

// trySeed is the seed for one of the tries of a case.
func (c winCase) trySeed(try int) uint64 { return c.seed + uint64(try)*1000 }

func winPath(c winCase) string { return filepath.Join("testdata", "wins", c.String()+".txt") }

// TestSearchWins lets the bot play, and records the moves of each try up to the win:
//
//	go test ./games/bombergo -run TestSearchWins -search -timeout 2h
func TestSearchWins(t *testing.T) {
	if !*searchWins {
		t.Skip("needs -search")
	}
	for _, c := range winCases() {
		if !strings.Contains(c.String(), *onlyWin) {
			continue
		}
		t.Run(c.String(), func(t *testing.T) {
			t.Parallel()
			r := c.round()
			var tries []string
			for try := 0; !r.isOver(); try++ {
				b := &bot{w: r.newWorld(c.trySeed(try))}
				hasWon := b.play()
				tries = append(tries, formatMoves(b.log))
				if hasWon {
					t.Logf("won after %d seconds with %d deaths", b.w.n/ticksPerSecond, try)
					if err := os.WriteFile(winPath(c), []byte(strings.Join(tries, "\n")+"\n"), 0o644); err != nil {
						t.Fatal(err)
					}
					return
				}
				t.Logf("try %d: state %d after %d seconds, %d enemies, boss %d", try, b.w.state, b.w.n/ticksPerSecond, b.w.numLiving(), b.w.extras.boss.health)
				if b.w.state != stateDied {
					break
				}
				r.lose(b.w)
			}
			t.Error("no win")
		})
	}
}

const dirLetters = ".RULD"

// formatMoves writes moves as text: a letter for the direction, B, X or T for a key, and how often it comes.
func formatMoves(moves []move) string {
	var sb strings.Builder
	for i := 0; i < len(moves); {
		n := 1
		for i+n < len(moves) && moves[i+n] == moves[i] {
			n++
		}
		m := moves[i]
		sb.WriteByte(dirLetters[m.dir])
		for _, k := range []struct {
			isDown bool
			letter byte
		}{{m.bomb, 'B'}, {m.detonate, 'X'}, {m.throw, 'T'}} {
			if k.isDown {
				sb.WriteByte(k.letter)
			}
		}
		fmt.Fprintf(&sb, "%d ", n)
		i += n
	}
	return strings.TrimSpace(sb.String())
}

func parseMoves(text string) ([]move, error) {
	var moves []move
	for _, f := range strings.Fields(text) {
		i := strings.IndexAny(f, "0123456789")
		if i < 1 {
			return nil, fmt.Errorf("bad move %q", f)
		}
		n, err := strconv.Atoi(f[i:])
		if err != nil {
			return nil, err
		}
		m := move{
			dir:  direction(strings.IndexByte(dirLetters, f[0])),
			bomb: strings.Contains(f[:i], "B"), detonate: strings.Contains(f[:i], "X"), throw: strings.Contains(f[:i], "T"),
		}
		for range n {
			moves = append(moves, m)
		}
	}
	return moves, nil
}

// TestWins plays the recorded wins again.
func TestWins(t *testing.T) {
	for _, c := range winCases() {
		text, err := os.ReadFile(winPath(c))
		if err != nil {
			t.Error(err)
			continue
		}
		r := c.round()
		tries := strings.Split(strings.TrimSpace(string(text)), "\n")
		for i, line := range tries {
			moves, err := parseMoves(line)
			if err != nil {
				t.Fatalf("%v: %v", c, err)
			}
			w := r.newWorld(c.trySeed(i))
			for _, m := range moves {
				w.tick(m)
			}
			want := stateDied
			if i == len(tries)-1 {
				want = stateWon
			}
			if w.state != want || r.isOver() {
				t.Errorf("%v: state %d after try %d, want %d", c, w.state, i, want)
			}
			if w.state == stateDied {
				r.lose(w)
			}
		}
	}
}
