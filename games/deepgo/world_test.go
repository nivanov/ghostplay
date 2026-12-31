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
	"math/rand/v2"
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

// simRound builds a round from a small map. The map is the inside of the round, its first character is the
// cell 1,1. All other cells are rock.
func simRound(rows ...string) *round {
	r := &round{angerSecs: 45}
	for y := range roundH {
		for x := range roundW {
			r.cells[y][x] = cellRock
		}
	}
	for y, row := range rows {
		for x, ch := range row {
			p := pos{x + 1, y + 1}
			switch ch {
			case '@':
				r.start = p
			case 's', 'b', 'w', 'f':
				r.creatures = append(r.creatures, creatureStart{at: p, kind: kind(strings.IndexRune("sbwf", ch))})
			}
			r.cells[p.y][p.x] = cellChars[ch]
		}
	}
	return r
}

// simWorld builds the world of a small map. A map without creatures gets a Burr that is closed in far away, so
// that the round is not won.
func simWorld(rows ...string) *world {
	r := simRound(rows...)
	if len(r.creatures) == 0 {
		p := pos{roundW - 2, roundH - 2}
		r.cells[p.y][p.x] = cellAir
		r.creatures = append(r.creatures, creatureStart{at: p, kind: kindBurr})
	}
	return newWorld(r, 1)
}

// freeze keeps creatures where they are: they are dazzled for a long time.
func freeze(w *world, ids ...int) {
	for _, id := range ids {
		w.creatures[id].mood, w.creatures[id].dazzle = moodDazzled, 10_000
	}
}

// tickN ticks n times with the same action and returns all events.
func tickN(w *world, n int, in action) []event {
	var events []event
	for range n {
		events = append(events, w.tick(in)...)
	}
	return events
}

// until ticks without an action until an event of the kind, and returns all events so far.
func until(t *testing.T, w *world, kind eventKind, limit int) []event {
	t.Helper()
	var events []event
	for range limit {
		events = append(events, w.tick(action{})...)
		if count(events, kind) > 0 {
			return events
		}
	}
	t.Fatalf("no event %d in %d ticks: %v", kind, limit, events)
	return nil
}

func count(events []event, kind eventKind) int {
	n := 0
	for _, e := range events {
		if e.kind == kind {
			n++
		}
	}
	return n
}

func find(t *testing.T, events []event, kind eventKind) event {
	t.Helper()
	for _, e := range events {
		if e.kind == kind {
			return e
		}
	}
	t.Fatalf("no event %d in %v", kind, events)
	return event{}
}

var (
	throwRight = action{dir: dirRight, isThrow: true}
	goRight    = action{dir: dirRight}
)

func TestTimeBonusAndWin(t *testing.T) {
	w := simWorld("@   s")
	freeze(w, 0)
	w.creatures[0].mood = moodDead
	ev := w.tick(action{})
	if w.phase != phaseWon || find(t, ev, evWon).points != 44*timePoints {
		t.Fatalf("phase %d, events %v", w.phase, ev)
	}
	if len(w.tick(goRight)) != 0 || w.player.at != (pos{1, 1}) {
		t.Error("a won world moves")
	}
}

func TestExtraLives(t *testing.T) {
	w := simWorld("@")
	for _, c := range []struct{ add, lives int }{{9999, 3}, {1, 4}, {24999, 4}, {1, 5}, {25000, 6}, {100000, 6}} {
		w.addScore(c.add)
		if w.lives != c.lives {
			t.Errorf("score %d: %d lives, want %d", w.score, w.lives, c.lives)
		}
	}
}

func TestDeathAndRestart(t *testing.T) {
	w := simWorld("@.  b")
	w.creatures[0].look = dirLeft
	tickN(w, 3, goRight) // Digs into the tunnel, where the Burr comes.
	until(t, w, evDeath, 60)
	at := w.creatures[0].at
	if w.phase != phaseDead || w.lives != 2 || at != w.player.at {
		t.Fatalf("phase %d, lives %d", w.phase, w.lives)
	}
	if w.canAct() {
		t.Error("a dead player can act")
	}
	ev := w.tick(goRight)
	if len(ev) != 1 || ev[0].kind != evRestart || w.player.at != (pos{1, 1}) || w.creatures[0].at != (pos{5, 1}) {
		t.Fatalf("restart: %v, player %v, Burr %v", ev, w.player.at, w.creatures[0].at)
	}
	if w.at(pos{2, 1}) != cellAir || w.time != 0 || w.player.safe != safeTicks {
		t.Error("the tunnel is gone, or the time or the safe ticks are wrong")
	}
}

func TestSafeTicks(t *testing.T) {
	w := simWorld("@ s")
	w.player.safe = safeTicks
	w.creatures[0].at, w.creatures[0].to = w.player.at, w.player.at
	for i := range safeTicks {
		if w.tick(action{}); w.phase != phasePlays {
			t.Fatalf("died in tick %d", i+1)
		}
	}
	if w.tick(action{}); w.phase != phaseDead {
		t.Error("no death after the safe ticks")
	}
}

func TestGiveUpAndGameOver(t *testing.T) {
	w := simWorld("@   s")
	w.player.safe = safeTicks
	for lives := 2; lives >= 0; lives-- {
		w.tick(action{giveUp: true})
		if w.lives != lives {
			t.Fatalf("%d lives, want %d", w.lives, lives)
		}
		w.tick(action{})
	}
	if w.phase != phaseLost || len(w.tick(action{giveUp: true})) != 0 {
		t.Error("the game is not over")
	}
}

func TestBlockedStartAfterRestart(t *testing.T) {
	w := simWorld("@  s ", "     ")
	w.cells[1][4], w.cells[1][1] = cellSlab, cellSlab
	w.tick(action{giveUp: true})
	w.tick(action{})
	for _, p := range []pos{w.player.at, w.creatures[0].at} {
		if !w.at(p).isOpen() {
			t.Errorf("%v is not open", p)
		}
	}
}

func TestClone(t *testing.T) {
	w := simWorld("@ s  s", "==    ", "TT    ")
	w.tick(throwRight)
	c := w.clone()
	tickN(w, 3, action{})
	w.breakProp(pos{1, 3}, w.newChain())
	w.breakProp(pos{2, 3}, w.newChain())
	tickN(w, 20, action{})
	if c.at(pos{1, 2}) != cellSlab || len(c.slabs[0].props) != 2 || c.slabs[0].cells[0] != (pos{1, 2}) || c.time != 1 {
		t.Error("the clone changed")
	}
}

// randomRound builds a full round with all kinds of cells and creatures.
func randomRound(rng *rand.Rand) *round {
	r := &round{angerSecs: 10}
	cells := []cell{cellAir, cellAir, cellAir, cellAir, cellEarth, cellEarth, cellEarth, cellGold, cellRock, cellGas}
	for y := range roundH {
		for x := range roundW {
			r.cells[y][x] = cellRock
			if x > 0 && y > 0 && x < roundW-1 && y < roundH-1 {
				r.cells[y][x] = cells[rng.IntN(len(cells))]
			}
		}
	}
	for range 4 {
		x, y := 1+rng.IntN(roundW-5), 1+rng.IntN(roundH-5)
		for i := range 4 {
			r.cells[y][x+i] = cellSlab
		}
		r.cells[y+1][x+rng.IntN(4)] = cellProp
	}
	r.start = pos{1, 1}
	r.cells[1][1] = cellAir
	for i := range 10 {
		p := pos{2 + rng.IntN(roundW-3), 2 + rng.IntN(roundH-3)}
		if r.cells[p.y][p.x] == cellSlab || r.cells[p.y][p.x] == cellProp ||
			slices.ContainsFunc(r.creatures, func(c creatureStart) bool { return c.at == p }) {
			continue
		}
		r.cells[p.y][p.x] = cellAir
		r.creatures = append(r.creatures, creatureStart{at: p, kind: kind(i % 4)})
	}
	return r
}

func checkWorld(t *testing.T, w *world, game, tick int) {
	t.Helper()
	if isBlocked(w.at(w.player.at)) && w.phase == phasePlays {
		t.Fatalf("game %d, tick %d: the player is in a blocked cell %v", game, tick, w.player.at)
	}
	used := map[pos]int{}
	for i := range w.creatures {
		c := &w.creatures[i]
		if !isWalking(c) {
			if c.mood == moodSliding && !slices.ContainsFunc(w.slides, func(s slide) bool { return slices.Contains(s.riders, i) }) {
				t.Fatalf("game %d, tick %d: a slider without a slide", game, tick)
			}
			continue
		}
		if !w.at(c.at).isOpen() {
			t.Fatalf("game %d, tick %d: creature %d is in cell %d", game, tick, i, w.at(c.at))
		}
		for _, p := range []pos{c.at, c.to} {
			if j, ok := used[p]; ok && j != i {
				t.Fatalf("game %d, tick %d: creatures %d and %d share %v", game, tick, i, j, p)
			}
			used[p] = i
		}
	}
	l := w.lantern
	if l.at.x < 1 || l.at.y < 1 || l.at.x >= roundW-1 || l.at.y >= roundH-1 {
		t.Fatalf("game %d, tick %d: the lantern is at %v", game, tick, l.at)
	}
	if l.state == lanternTaken && !isWalking(&w.creatures[l.thief]) {
		t.Fatalf("game %d, tick %d: the thief is gone", game, tick)
	}
}

func TestRandomPlay(t *testing.T) {
	games := 300
	if testing.Short() {
		games = 30
	}
	for game := range games {
		rng := rand.New(rand.NewPCG(uint64(game), 7))
		r := randomRound(rng)
		w, same := newWorld(r, 5), newWorld(r, 5)
		var in action
		var half, halfCopy *world
		var rest []action
		for tick := range 1500 {
			if rng.IntN(6) == 0 {
				in = action{dir: dir(rng.IntN(5)), isThrow: rng.IntN(3) == 0}
			}
			in.giveUp = rng.IntN(600) == 0
			if tick == 200 {
				half, halfCopy = w.clone(), w.clone()
			}
			if tick >= 200 {
				rest = append(rest, in)
			}
			ev := slices.Clone(w.tick(in))
			if !slices.Equal(ev, same.tick(in)) {
				t.Fatalf("game %d, tick %d: not the same result", game, tick)
			}
			checkWorld(t, w, game, tick)
		}
		for _, in := range rest {
			half.tick(in)
		}
		if half.score != w.score || half.lives != w.lives || half.cells != w.cells || half.player != w.player {
			t.Fatalf("game %d: the clone went another way", game)
		}
		if halfCopy.time != min(200, halfCopy.time) || halfCopy.phase == phaseWon && halfCopy.creaturesLeft() > 0 {
			t.Fatalf("game %d: the second clone changed", game)
		}
		// A lantern that is not held comes back or a Filch drops it.
		for range 400 {
			if w.lantern.state == lanternHeld || w.phase != phasePlays {
				break
			}
			w.player.safe = 2
			w.tick(action{})
		}
		if w.phase == phasePlays && w.lantern.state != lanternHeld && w.lantern.state != lanternTaken {
			t.Fatalf("game %d: the lantern is lost at %v", game, w.lantern.at)
		}
	}
}

func BenchmarkTick(b *testing.B) {
	r := randomRound(rand.New(rand.NewPCG(1, 7)))
	w := newWorld(r, 1)
	for b.Loop() {
		w.player.safe = 100
		w.tick(action{})
		if w.phase != phasePlays || w.time > 500 {
			w = newWorld(r, 1)
		}
	}
}

func BenchmarkClone(b *testing.B) {
	w := newWorld(randomRound(rand.New(rand.NewPCG(1, 7))), 1)
	for b.Loop() {
		w.clone()
	}
}

// actions reads written actions: a letter and the number of its ticks. u, l, d and r move, a capital letter
// turns and throws, and a dot waits.
func actions(t *testing.T, text string) []action {
	t.Helper()
	var result []action
	for _, f := range strings.Fields(text) {
		i := strings.IndexByte("uldrULDR.", f[0])
		n, err := strconv.Atoi(f[1:])
		if i < 0 || err != nil {
			t.Fatalf("bad actions %q", f)
		}
		var a action
		if i < 8 {
			a = action{dir: allDirs[i%4], isThrow: i >= 4}
		}
		for range n {
			result = append(result, a)
		}
	}
	return result
}

func TestWinRound1(t *testing.T) {
	rounds, err := loadRounds()
	if err != nil {
		t.Fatal(err)
	}
	w := newWorld(rounds[0], 1)
	for _, a := range actions(t, "u9 r24 u3 r9 u2 R1 r2 d33 r9 R1 r1") {
		w.tick(a)
	}
	if w.phase != phaseWon || w.lives != startLives || w.score != 1305 {
		t.Errorf("phase %d, %d creatures left, %d lives, score %d", w.phase, w.creaturesLeft(), w.lives, w.score)
	}
}
