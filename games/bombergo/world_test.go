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
	"reflect"
	"slices"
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

func TestWorldExit(t *testing.T) {
	// Not before the center, and not with a living enemy.
	w := testWorld(t, classicRules, 1, "", " @e")
	e := putEnemy(w, typePuff, 29, 11)
	e.wait = 1000
	w.player.place = placeAt(2, 1)
	ticks(w, 10, move{})
	if w.state != statePlaying {
		t.Fatal("won with an enemy")
	}
	w.killEnemy(e, 0)
	w.player.u = 7
	w.n = 1
	wantEvent(t, w.tick(move{}), evAllDead)
	if w.state != statePlaying {
		t.Fatal("won beside the center")
	}
	wantEvent(t, w.tick(move{dir: dirRight}), evWon)
	if w.state != stateWon || w.tick(move{}) != nil {
		t.Errorf("state %d", w.state)
	}
	r := newRound(classicRules, 1, startPowers())
	r.win(w)
	if r.lives != 4 {
		t.Errorf("%d lives after the stage, want 4", r.lives)
	}
}

func TestWorldExitAndPowerHit(t *testing.T) {
	for stage := 1; stage <= 50; stage++ {
		for _, row := range []string{" oe", " op"} {
			w := testWorld(t, classicRules, stage, "", row)
			w.player.place = placeAt(1, 11)
			w.bombs[0].fuse = 1
			w.tick(move{})
			for _, e := range w.enemies {
				if e.typ != enemyType(stages[stage-1].power) || e.wait != 30 || w.cellOf(e.place) != w.cell(2, 1) {
					t.Fatalf("stage %d, %q: enemy %+v", stage, row, e)
				}
			}
			want := tileExit
			if row == " op" {
				want = tileFloor
			}
			if got := w.tiles[w.cell(2, 1)]; got != want {
				t.Fatalf("stage %d, %q: tile %d after the hit", stage, row, got)
			}
		}
	}
}

// Only the free places are filled.
func TestWorldExitHitWithEnemies(t *testing.T) {
	w := testWorld(t, classicRules, 1, "", " oe")
	w.player.place = placeAt(1, 11)
	for range 4 {
		putEnemy(w, typeKeg, 29, 11).wait = 100
	}
	w.bombs[0].fuse = 1
	events := w.tick(move{})
	if n := len(eventsOf(events, evEnemy)); n != 6 || w.numLiving() != 10 {
		t.Errorf("%d enemies came out, %d live", n, w.numLiving())
	}
}

func TestWorldTime(t *testing.T) {
	w := testWorld(t, classicRules, 1)
	w.powers.Mystery = 1_000_000
	putEnemy(w, typePuff, 29, 11).wait = 1_000_000
	events := ticks(w, 200*64-1, move{})
	if w.timeLeft != 1 || len(eventsOf(events, evTimeOver))+len(eventsOf(events, evEnemy)) != 0 {
		t.Fatalf("%d units left one tick before the end", w.timeLeft)
	}
	wantEvent(t, w.tick(move{}), evTimeOver)
	for _, e := range w.enemies {
		if e.typ != typeSpark || e.wait != 30 || w.tiles[w.cellOf(e.place)] != tileFloor {
			t.Fatalf("enemy %+v at time 0", e)
		}
	}
	events = ticks(w, 1000, move{})
	if w.timeLeft != 0 || len(eventsOf(events, evTimeOver)) != 0 || w.state != statePlaying {
		t.Errorf("after the time: %d left, state %d", w.timeLeft, w.state)
	}
}

func TestWorldMystery(t *testing.T) {
	w := testWorld(t, classicRules, 1)
	w.powers.add(powerMystery)
	e := putEnemy(w, typePuff, 1, 1)
	e.stun = 1_000_000
	ticks(w, 2000, move{})
	if w.isDying() {
		t.Fatal("killed with Mystery")
	}
	ticksUntil(t, w, evPlayerDied, 100)
	if w.n < 2040 || w.n > 2042 {
		t.Errorf("killed after %d ticks, want 2040", w.n)
	}
}

func TestWorldKillPoints(t *testing.T) {
	type kill struct {
		tick int
		typ  enemyType
		want int
	}
	many := []kill{}
	for i, p := range []int{8000, 10000, 20000, 40000, 80000, 100000, 200000, 400000, 800000, 800000, 800000} {
		many = append(many, kill{i, typeSpark, p})
	}
	for name, kills := range map[string][]kill{
		"one by one":  {{0, typePuff, 100}, {100, typeKeg, 400}, {200, typeSpark, 8000}},
		"three":       {{5, typePuff, 100}, {5, typePuff, 200}, {5, typePuff, 400}},
		"mixed":       {{0, typeKeg, 400}, {1, typePuff, 200}, {2, typeGrin, 2000}},
		"in 60 ticks": {{10, typePuff, 100}, {69, typePuff, 200}},
		"after them":  {{10, typePuff, 100}, {70, typePuff, 100}},
		"not longer":  {{0, typePuff, 100}, {40, typePuff, 200}, {60, typePuff, 100}, {119, typePuff, 200}},
		"end of list": many,
	} {
		w := testWorld(t, classicRules, 1)
		sum := 0
		for i, k := range kills {
			w.n = k.tick
			w.events = w.events[:0]
			w.killEnemy(putEnemy(w, k.typ, 9, 9), 0)
			if got := wantEvent(t, w.events, evKill).n; got != k.want {
				t.Errorf("%s: kill %d gives %d points, want %d", name, i, got, k.want)
			}
			sum += k.want
			w.enemies = [maxEnemies]enemy{}
		}
		if w.points != sum {
			t.Errorf("%s: %d points, want %d", name, w.points, sum)
		}
	}
}

// Kills in the same step are counted in the order of the places.
func TestWorldKillOrder(t *testing.T) {
	w := testWorld(t, classicRules, 1, "", " o")
	w.player.place = placeAt(1, 11)
	for _, typ := range []enemyType{typeGrin, typePuff, typeKeg} {
		putEnemy(w, typ, 2, 1).stun = 100
	}
	w.bombs[0].fuse = 1
	var got []int
	for _, e := range eventsOf(w.tick(move{}), evKill) {
		got = append(got, e.n)
	}
	if want := []int{800, 200, 1000}; !slices.Equal(got, want) {
		t.Errorf("points %v, want %v", got, want)
	}
}

// randomPlayer presses keys like a child: it keeps a direction for a while, and places many bombs.
type randomPlayer struct {
	dice dice
	dir  direction
}

func (p *randomPlayer) move() move {
	d := &p.dice
	if d.intN(20) == 0 {
		p.dir = direction(d.intN(5))
	}
	return move{
		dir: p.dir, look: direction(d.intN(5)),
		bomb: d.intN(30) == 0, detonate: d.intN(60) == 0, throw: d.intN(60) == 0,
	}
}

// randomPowers gives some power-ups, so that random play gets to more of the rules.
func randomPowers(d *dice) powers {
	p := startPowers()
	for up := powerBomb; up < numPowers; up++ {
		if d.intN(3) == 0 {
			p.add(up)
		}
	}
	p.Mystery = d.intN(2) * p.Mystery
	return p
}

// checkExtrasFree checks that nothing of the Normal mode is in a world.
func checkExtrasFree(t *testing.T, w *world, events []event) {
	t.Helper()
	for _, e := range events {
		if e.kind >= evKick {
			t.Fatalf("stage %d: event %d of the extras in Classic", w.stage, e.kind)
		}
	}
	x := &w.extras
	for i := range w.w * w.h {
		if w.tiles[i] == tileItem || x.ground[i] != groundPlain || x.hidden[i] != powerNone ||
			x.aim[i] != 0 || x.strike[i] != 0 || x.slag[i] != 0 {
			t.Fatalf("stage %d: tile %d has something of the extras in Classic", w.stage, i)
		}
	}
	if x.boss.world != 0 || x.lastChain != 0 || w.w != arenaW || w.h != arenaH {
		t.Fatalf("stage %d: boss or chain in Classic", w.stage)
	}
}

func TestClassicIsPure(t *testing.T) {
	for first := 1; first <= 41; first += 10 {
		p := randomPlayer{dice: newDice(uint64(first), 3)}
		var w *world
		for n := range 10_000 {
			if w == nil || w.state != statePlaying {
				stage, seed := first+p.dice.intN(10), uint64(n)
				w = newWorld(classicRules, stage, randomPowers(&p.dice), seed)
				if p.dice.intN(5) == 0 {
					w = newBonusWorld(classicRules, 5*(1+p.dice.intN(9)), w.powers, seed)
				}
				w.powers.Kick, w.powers.Throw = true, true // They do nothing in Classic.
			}
			checkExtrasFree(t, w, w.tick(p.move()))
		}
	}
}

// checkAlways checks what is true after every tick.
func checkAlways(t *testing.T, w *world) {
	t.Helper()
	check := func(what string, p place) {
		if p.u < 0 || p.u > 15 || p.v < 0 || p.v > 15 || p.x < 0 || p.x >= w.w || p.y < 0 || p.y >= w.h {
			t.Fatalf("stage %d, tick %d: %s at %+v", w.stage, w.n, what, p)
		}
		if w.isSolid(w.cellOf(p)) {
			t.Fatalf("stage %d, tick %d: %s on a solid tile, %+v", w.stage, w.n, what, p)
		}
	}
	check("the player", w.player.place)
	for i := range w.enemies {
		if e := &w.enemies[i]; e.typ != noEnemy {
			check("an enemy", e.place)
		}
	}
	bombs := 0
	for i := range w.bombs {
		if b := &w.bombs[i]; b.state != bombNone {
			if b.state != bombFlies { // A thrown one is over everything.
				check("a bomb", b.place)
			}
			if !b.slag {
				bombs++
			}
		}
	}
	for i := range w.w * w.h {
		if b := w.bombAt(i); b != nil && b.state != bombLies && b.state != bombLit {
			t.Fatalf("stage %d, tick %d: the grid has a bomb of the state %d", w.stage, w.n, b.state)
		}
	}
	if bombs > 10 || w.numLiving() > 10 {
		t.Fatalf("stage %d, tick %d: %d bombs, %d enemies", w.stage, w.n, bombs, w.numLiving())
	}
	if b := &w.extras.boss; b.world != 0 {
		check("the boss", placeAt(b.x, 1)) // It floats over everything.
		if b.u < 0 || b.u > 15 || b.v < 0 || b.v > 15 {
			t.Fatalf("stage %d: boss at %+v", w.stage, b.place)
		}
	}
}

// playTwice plays two worlds of the same seed with the same random moves, and checks each tick.
func playTwice(t *testing.T, seed uint64, numTicks int, newOne func(powers) *world) {
	t.Helper()
	pw := newDice(seed, 4)
	ups := randomPowers(&pw)
	a, b := newOne(ups), newOne(ups)
	pa, pb := randomPlayer{dice: newDice(seed, 5)}, randomPlayer{dice: newDice(seed, 5)}
	// The player lives for longer with Mystery, so that the world gets further.
	a.powers.Mystery, b.powers.Mystery = int(seed%3)*700, int(seed%3)*700
	for range numTicks {
		ea, eb := a.tick(pa.move()), b.tick(pb.move())
		if !slices.Equal(ea, eb) {
			t.Fatalf("stage %d, seed %d, tick %d: events %v and %v", a.stage, seed, a.n, ea, eb)
		}
		checkAlways(t, a)
		if a.state != statePlaying {
			break
		}
	}
	if !reflect.DeepEqual(a, b) {
		t.Fatalf("stage %d, seed %d: two different worlds", a.stage, seed)
	}
}

func TestAlwaysTrue(t *testing.T) {
	for seed := range uint64(100) {
		for _, r := range []*rules{classicRules, normalRules} {
			// Each seed has two stages, so that all 50 come up.
			for _, stage := range []int{int(seed%50) + 1, int(seed*7%50) + 1} {
				playTwice(t, seed, 1500, func(p powers) *world { return newWorld(r, stage, p, seed) })
			}
		}
	}
}

func TestAlwaysTrueBonusAndBoss(t *testing.T) {
	for seed := range uint64(40) {
		for _, r := range []*rules{classicRules, normalRules} {
			stage := 5 * (int(seed%9) + 1)
			playTwice(t, seed, 2000, func(p powers) *world { return newBonusWorld(r, stage, p, seed) })
		}
		stage := 10 * (int(seed%5) + 1)
		playTwice(t, seed, 3000, func(p powers) *world { return newBossWorld(normalRules, stage, p, seed, 0) })
	}
}
