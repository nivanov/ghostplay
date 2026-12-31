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

func TestBossArena(t *testing.T) {
	health := []int{1: 3, 4, 5, 6, 8}
	for world := 1; world <= numWorlds; world++ {
		for _, p := range []powers{{Bombs: 1, Flame: 1}, {Bombs: 3, Flame: 2}, {Bombs: 2, Flame: 3}} {
			w := newBossWorld(normalRules, world*10, p, 1, 0)
			count := map[tile]int{}
			for _, k := range w.tiles[:w.w*w.h] {
				count[k]++
			}
			hidden := map[power]int{}
			for i, up := range w.extras.hidden {
				if up != powerNone {
					hidden[up]++
					if w.tiles[i] != tileBrick {
						t.Errorf("world %d: hidden %s isn't behind a brick", world, up)
					}
				}
			}
			b := &w.extras.boss
			if w.w != 17 || w.h != 11 || count[tileBrick] != 16 || b.health != health[world] ||
				b.place != placeAt(8, 5) || w.player.place != placeAt(1, 1) || w.timeLeft != 200 {
				t.Errorf("world %d: %dx%d, %d bricks, boss %+v", world, w.w, w.h, count[tileBrick], b)
			}
			if hidden[powerBomb] != max(3-p.Bombs, 0) || hidden[powerFlame] != max(2-p.Flame, 0) {
				t.Errorf("world %d with %d bombs and range %d: hidden %v", world, p.Bombs, p.Flame, hidden)
			}
		}
	}
}

func TestBossPhases(t *testing.T) {
	for _, c := range []struct {
		name             string
		health, time     int
		move, warn, rest int
	}{
		{"slow", 3, 200, 180, 60, 90},
		{"two of three", 2, 200, 180, 60, 90},
		{"half health", 1, 200, 120, 45, 60},
		{"no time", 3, 0, 120, 45, 60},
	} {
		t.Run(c.name, func(t *testing.T) {
			w := exBoss(t, 1)
			w.extras.boss.health, w.timeLeft = c.health, c.time
			w.extras.boss.startPhase(w, bossMoves)
			var warns, attacks []int
			for w.n < 900 {
				w.powers.Mystery = mysteryTicks
				for _, e := range w.tick(move{}) {
					switch e.kind {
					case evBossWarns:
						warns = append(warns, w.n-1)
					case evBossAttacks:
						attacks = append(attacks, w.n-1)
					}
				}
			}
			if warns[0]+1 != c.move || attacks[0]-warns[0] != c.warn || warns[1]-attacks[0] != 32+c.rest+c.move {
				t.Errorf("warnings %v, attacks %v", warns, attacks)
			}
		})
	}
}

// bossAttack makes a boss warn with the player on a tile.
func bossAttack(t *testing.T, num, x, y int) *world {
	t.Helper()
	w := exBoss(t, num)
	w.player.place = placeAt(x, y)
	b := &w.extras.boss
	b.left = 1
	exWarn(t, w)
	return w
}

func TestBossRoots(t *testing.T) {
	w := bossAttack(t, 1, 3, 5)
	got := exAimed(w)
	for y := range w.h {
		for x := range w.w {
			want := (x == 3 || y == 5) && !w.isSolid(w.cell(x, y))
			if got[[2]int{x, y}] != want {
				t.Errorf("tile %d, %d: aimed %t", x, y, !want)
			}
		}
	}
}

func TestBossRootsStrike(t *testing.T) {
	w := bossAttack(t, 1, 3, 5)
	w.powers.Mystery = mysteryTicks
	w.tiles[w.cell(3, 7)] = tileBrick
	w.addBomb(w.cell(11, 5), 900, false)
	struck, exploded := 0, false
	for range bossWarnTicks + 80 {
		for _, e := range w.tick(move{}) {
			exploded = exploded || e.kind == evExplosion
		}
		if w.isStruck(w.cell(1, 5)) {
			struck++
		}
	}
	if struck != 32 || !exploded || w.tiles[w.cell(3, 7)] != tileFloor {
		t.Errorf("struck for %d ticks, bomb %t, brick %d", struck, exploded, w.tiles[w.cell(3, 7)])
	}
}

func TestBossAttackKillsWithFlamePass(t *testing.T) {
	w := bossAttack(t, 1, 1, 7)
	w.powers.FlamePass = true
	wantEvent(t, ticks(w, bossWarnTicks+8, move{}), evPlayerDied)
}

func TestBossSlagLumps(t *testing.T) {
	short := 0
	for seed := range uint64(300) {
		w := exBoss(t, 2)
		w.extras.dice = newDice(seed, 3)
		w.player.place = placeAt(1, 7)
		w.extras.boss.left = 1
		exWarn(t, w)
		aimed := exAimed(w)
		if len(aimed) != numSlag {
			short++
		} else if !aimed[[2]int{1, 7}] && seed == 0 {
			t.Errorf("no lump at the player: %v", aimed)
		}
	}
	if short > 0 {
		t.Errorf("%d of 300 attacks have fewer than 3 lumps", short)
	}
}

// A lump that lands must become a bomb that waits 120 ticks, whatever the tick of the landing is.
func TestBossSlagBombWaits(t *testing.T) {
	for start := range 4 {
		w := exBoss(t, 2)
		w.n = 400 + start
		w.powers.Mystery = mysteryTicks
		b := &w.extras.boss
		b.attack, b.phase, b.left = attackSlag, bossAttacks, bossStrikeTicks
		at := w.cell(3, 7)
		w.extras.aim[at] = 1
		landed := w.n
		n := ticksUntil(t, w, evExplosion, 200)
		if got := n - landed; got < slagTicks {
			t.Errorf("landing in tick %d: explodes after %d ticks, want at least %d", landed, got, slagTicks)
		}
	}
}

func TestBossSlagRangeAndBelts(t *testing.T) {
	w := exBoss(t, 2)
	exGround(w, groundBeltLeft, [2]int{5, 9})
	w.powers.Flame = 5
	w.addBomb(w.cell(3, 7), 1, true)
	ticks(w, 4, move{})
	if w.flames[w.cell(5, 7)] == 0 || w.flames[w.cell(6, 7)] != 0 {
		t.Error("a slag bomb doesn't have range 2")
	}
	w.player.place = placeAt(1, 1)
	w.extras.boss.left = 1
	exWarn(t, w)
	w.powers.Mystery = mysteryTicks
	for i, want := range []ground{groundBeltRight, groundBeltLeft} {
		ticksUntil(t, w, evBossAttacks, 600)
		if got := w.extras.ground[w.cell(5, 9)]; got != want {
			t.Errorf("attack %d: belt %d", i+1, got)
		}
		w.powers.Mystery = mysteryTicks
	}
}

func TestBossRay(t *testing.T) {
	for _, c := range []struct{ px, py, dx, dy int }{{15, 5, 1, 0}, {1, 5, -1, 0}, {7, 1, 0, -1}, {9, 9, 0, 1}} {
		w := bossAttack(t, 3, c.px, c.py)
		got := exAimed(w)
		bx, by := w.extras.boss.x, w.extras.boss.y
		for y := range w.h {
			for x := range w.w {
				along, side := (x-bx)*c.dx+(y-by)*c.dy, (x-bx)*c.dy+(y-by)*c.dx
				want := along > 0 && abs(side) <= 1 && !w.isSolid(w.cell(x, y))
				if got[[2]int{x, y}] != want {
					t.Errorf("player %d, %d: tile %d, %d aimed %t", c.px, c.py, x, y, !want)
				}
			}
		}
		w.powers.Mystery = mysteryTicks
		probe := [2]int{bx + 2*c.dx, by + 2*c.dy}
		struck := 0
		for range bossWarnTicks + 90 {
			w.tick(move{})
			if w.isStruck(w.cell(probe[0], probe[1])) {
				struck++
			}
		}
		if struck != rayTicks || w.extras.ground[w.cell(probe[0], probe[1])] != groundIce {
			t.Errorf("struck for %d ticks, ground %d", struck, w.extras.ground[w.cell(probe[0], probe[1])])
		}
	}
}

func TestBossRing(t *testing.T) {
	seen := map[bool]bool{}
	for seed := range uint64(20) {
		w := exBoss(t, 4)
		w.extras.dice = newDice(seed, 5)
		w.player.place = placeAt(1, 1)
		w.extras.boss.left = 1
		exWarn(t, w)
		w.powers.Mystery = mysteryTicks
		b := w.extras.boss
		got := exAimed(w)
		isHor := got[[2]int{b.x + 1, b.y}]
		seen[isHor] = true
		for y := 1; y < w.h-1; y++ {
			for x := 1; x < w.w-1; x++ {
				dx, dy := abs(x-b.x), abs(y-b.y)
				if dx == dy || w.isSolid(w.cell(x, y)) {
					continue
				}
				if got[[2]int{x, y}] != ((dx > dy) == isHor) {
					t.Fatalf("seed %d: tile %d, %d from the boss: aimed %t", seed, x-b.x, y-b.y, got[[2]int{x, y}])
				}
			}
		}
		a := ticksUntil(t, w, evBossAttacks, 100)
		first := map[[2]int]int{}
		for range 90 {
			n := w.n
			w.tick(move{})
			for p := range got {
				if _, ok := first[p]; !ok && w.isStruck(w.cell(p[0], p[1])) {
					first[p] = n
				}
			}
		}
		for p := range got {
			dist := max(abs(p[0]-b.x), abs(p[1]-b.y))
			if want := a + 1 + (dist-1)*8; first[p] != want {
				t.Fatalf("tile at distance %d struck in tick %d, want %d", dist, first[p], want)
			}
		}
	}
	if !seen[true] || !seen[false] {
		t.Error("always the same quarters")
	}
}

func TestBossBodyKills(t *testing.T) {
	for _, c := range []struct {
		dx, dy int
		dies   bool
	}{{0, 0, true}, {1, 0, true}, {-1, 0, true}, {0, 1, true}, {0, -1, true}, {1, 1, false}, {2, 0, false}} {
		w := exBoss(t, 1)
		w.n = 1
		w.player.place = placeAt(8+c.dx, 5+c.dy)
		w.extras.boss.phase = bossRests
		w.tick(move{})
		if w.isDying() != c.dies {
			t.Errorf("at %d, %d from the center: dies %t", c.dx, c.dy, !c.dies)
		}
	}
}

func TestBossHurtPause(t *testing.T) {
	w := exBoss(t, 5)
	w.player.place = placeAt(1, 1)
	b := &w.extras.boss
	b.phase, b.left = bossRests, 10_000
	var hits []int
	for w.n < 400 {
		w.flames[w.cell(b.x+1, b.y+1)] = 2 // A tile at the edge of the 3x3.
		if len(eventsOf(w.tick(move{}), evBossHit)) > 0 {
			hits = append(hits, w.n-1)
		}
		b.jump = 0
	}
	for i := 1; i < len(hits); i++ {
		if got := hits[i] - hits[i-1]; got < bossHurtTicks || got > bossHurtTicks+stepTicks {
			t.Errorf("hit again after %d ticks", got)
		}
	}
	if len(hits) != 5 || b.health != 3 {
		t.Errorf("hits %v, health %d", hits, b.health)
	}
}

func TestBossMovement(t *testing.T) {
	// The boss moves at half a unit per tick, and stands during warnings and attacks.
	w := exBoss(t, 1)
	w.powers.Mystery = mysteryTicks
	w.player.place = placeAt(15, 5)
	ticks(w, 40, move{})
	if x, _ := exUnits(w.extras.boss.place); x != 8*16+8+20 {
		t.Errorf("boss at unit %d after 40 ticks", x)
	}
	for world := 1; world <= numWorlds; world++ {
		w := exBoss(t, world)
		b := &w.extras.boss
		onBorder, flash := false, -1
		var at place
		for w.n < 3000 {
			w.powers.Mystery = mysteryTicks
			b.health = bosses[world].health // Its own slag bombs would win the fight.
			phase := b.phase
			at = b.place
			ev := w.tick(move{})
			if (phase == bossWarns || phase == bossAttacks) && b.place != at {
				t.Fatalf("world %d moves while it warns or attacks", world)
			}
			if b.x < 2 || b.x > 14 || b.y < 2 || b.y > 8 {
				t.Fatalf("world %d: boss at %+v", world, b.place)
			}
			switch world {
			case 2:
				isBorder := b.x == 2 || b.x == 14 || b.y == 2 || b.y == 8
				if onBorder && !isBorder {
					t.Fatalf("Slagjaw leaves the border: %+v", b.place)
				}
				onBorder = onBorder || isBorder
			case 4:
				for _, e := range ev {
					if e.kind == evBossFlash {
						flash = w.n
						if w.distance(e.cell, w.cellOf(w.player.place)) < bossMinJumpDist {
							t.Fatal("jumps next to the player")
						}
					}
				}
				if b.place != at && (flash < 0 || w.n-flash+1 != bossFlashTicks && w.n-flash != bossFlashTicks) {
					t.Fatalf("jumps %d ticks after the flash", w.n-flash)
				}
			}
		}
		if world == 2 && !onBorder {
			t.Error("Slagjaw never reaches the border")
		}
		if world == 4 && flash < 0 {
			t.Error("Surge never jumps")
		}
	}
}

func TestBossHollowAttacks(t *testing.T) {
	w := exBoss(t, 5)
	var got []int
	for len(got) < 6 && w.n < 6000 {
		w.powers.Mystery = mysteryTicks
		w.extras.boss.health = bosses[5].health
		w.extras.boss.place = placeAt(8, 5)
		for _, e := range w.tick(move{}) {
			if e.kind == evBossAttacks {
				got = append(got, e.n)
			}
		}
		// Stand far from the broken floor.
		w.player.place = placeAt(1, 1)
		for i := range w.w * w.h {
			if w.extras.ground[i] == groundGap {
				w.extras.ground[i], w.extras.timer[i] = groundPlain, 0
			}
		}
	}
	if want := []int{1, 2, 3, 4, 1, 2}; !slices.Equal(got, want) {
		t.Errorf("attacks %v, want %v", got, want)
	}
}

func TestBossHollowBreaksTheFloor(t *testing.T) {
	w := bossAttack(t, 5, 3, 7)
	w.powers.Mystery = mysteryTicks
	probe := w.cell(1, 7)
	ticksUntil(t, w, evHole, 200)
	broke := w.n - 1
	if !w.isHole(probe) {
		t.Fatal("the floor of the attack isn't broken")
	}
	w.extras.boss.phase, w.extras.boss.left = bossRests, 10_000
	for w.isHole(probe) && w.n < broke+700 {
		w.powers.Mystery = mysteryTicks
		w.tick(move{})
	}
	if got := w.n - 1 - broke; got != bossGapTicks {
		t.Errorf("floor back after %d ticks, want %d", got, bossGapTicks)
	}
}

func TestBossHollowJumps(t *testing.T) {
	for health := 8; health > 1; health-- {
		w := exBoss(t, 5)
		b := &w.extras.boss
		b.health, b.phase, b.left = health, bossRests, 1000
		w.flames[w.cellOf(b.place)] = 2
		wantsJump := health == 7 || health == 5 || health == 3
		if ev := w.tick(move{}); (len(eventsOf(ev, evBossFlash)) == 1) != wantsJump {
			t.Errorf("from health %d: jump %t", health, !wantsJump)
		}
	}
}

// The spec says both that the boss jumps at a lost quarter and that it doesn't move while it warns and
// attacks.
func TestBossHollowStandsWhileItWarns(t *testing.T) {
	w := exBoss(t, 5)
	b := &w.extras.boss
	b.health, b.phase, b.left = 7, bossWarns, 1000
	at := b.place
	w.flames[w.cellOf(b.place)] = 2
	if ticks(w, 40, move{}); b.place != at {
		t.Error("The Hollow jumps during its warning")
	}
}

func TestBossWin(t *testing.T) {
	for world := 1; world <= numWorlds; world++ {
		w := exBoss(t, world)
		w.tiles[w.cell(15, 9)] = tileBrick
		b := &w.extras.boss
		b.health = 1
		w.flames[w.cellOf(b.place)] = 2
		ev := ticks(w, bossDeathTicks+8, move{})
		wantEvent(t, ev, evBossDead)
		wantEvent(t, ev, evWon)
		if w.points != 10_000*world || w.state != stateWon || w.tiles[w.cell(15, 9)] != tileFloor {
			t.Errorf("world %d: %d points, state %d, tile %d", world, w.points, w.state, w.tiles[w.cell(15, 9)])
		}
	}
}

// fairState is a random moment in a boss fight, just before a warning.
func fairState(t *testing.T, rng *rand.Rand, num int) *world {
	t.Helper()
	p := powers{Bombs: 3, Flame: 2, Speed: rng.IntN(2) == 0}
	w := newBossWorld(normalRules, num*10, p, rng.Uint64(), 1+rng.IntN(bosses[num].health))
	b, x := &w.extras.boss, &w.extras
	w.n = rng.IntN(2000)
	if rng.IntN(10) == 0 {
		w.timeLeft = 0
	}
	switch num {
	case 2:
		b.x, b.y = 2+rng.IntN(13), 2+6*rng.IntN(2)
		if rng.IntN(3) == 0 {
			b.x, b.y = 2+12*rng.IntN(2), 2+rng.IntN(7)
		}
		if rng.IntN(2) == 0 {
			w.turnBelts()
		}
	case 4:
		places := [][2]int{{8, 5}, {4, 3}, {12, 3}, {4, 7}, {12, 7}}
		i := rng.IntN(len(places))
		b.x, b.y = places[i][0], places[i][1]
	default:
		b.x, b.y = 2+rng.IntN(13), 2+rng.IntN(7)
	}
	b.numAtt = rng.IntN(4)
	cell := func() int {
		for {
			i := rng.IntN(w.w * w.h)
			if w.isPlain(i) && !w.isBossBody(i) {
				return i
			}
		}
	}
	at := cell()
	w.player.place = placeAt(w.xy(at))
	if d := direction(1 + rng.IntN(4)); rng.IntN(2) == 0 {
		for range rng.IntN(8) {
			w.stepPlayer(&w.player.place, d)
		}
	}
	for range rng.IntN(4) {
		if i := cell(); i != w.cellOf(w.player.place) {
			w.addBomb(i, 100_000, false)
		}
	}
	if num == 3 {
		for range rng.IntN(3) { // Ice from rays before.
			d := rng.IntN(2)
			line := 1 + rng.IntN(7)
			for i := range w.w * w.h {
				cx, cy := w.xy(i)
				if v := [2]int{cy, cx}[d]; !w.isSolid(i) && v >= line && v < line+3 && x.ground[i] == groundPlain {
					x.ground[i] = groundIce
				}
			}
		}
	}
	if num == 5 {
		for range rng.IntN(20) { // Broken floor from attacks before.
			if i := cell(); i != w.cellOf(w.player.place) {
				x.ground[i], x.timer[i] = groundGap, bossGapTicks
			}
		}
	}
	return w
}

// fairWalk walks to a tile during a warning with real ticks. It reports whether the player is there and alive
// when the attack starts, and whether they are still alive at its end.
func fairWalk(w *world, target int) (isThere, isAlive bool) {
	dist := map[int]int{target: 0}
	for queue := []int{target}; len(queue) > 0; queue = queue[1:] {
		for d := dirRight; d <= dirDown; d++ {
			next := w.next(queue[0], d)
			if _, ok := dist[next]; !ok && (w.playerHit(next) == hitNone || next == w.cellOf(w.player.place)) &&
				!w.isBossBody(next) {
				dist[next] = dist[queue[0]] + 1
				queue = append(queue, next)
			}
		}
	}
	if _, ok := dist[w.cellOf(w.player.place)]; !ok {
		return false, false
	}
	steer := func() move {
		cell, p := w.cellOf(w.player.place), w.player.place
		if cell == target {
			switch {
			case p.u < halfUnit:
				return move{dir: dirRight}
			case p.u > halfUnit:
				return move{dir: dirLeft}
			case p.v < halfUnit:
				return move{dir: dirDown}
			case p.v > halfUnit:
				return move{dir: dirUp}
			}
			return move{}
		}
		for d := dirRight; d <= dirDown; d++ {
			if n, ok := dist[w.next(cell, d)]; ok && n < dist[cell] {
				return move{dir: d}
			}
		}
		return move{}
	}
	for w.state == statePlaying && w.extras.boss.phase == bossWarns && !w.isDying() {
		w.tick(steer())
	}
	if w.isDying() || w.cellOf(w.player.place) != target || w.extras.aim[target] != 0 {
		return false, false
	}
	for w.state == statePlaying && w.extras.boss.phase == bossAttacks && !w.isDying() {
		w.tick(steer())
	}
	return true, !w.isDying()
}

// fairEscape tries to get to each tile that isn't attacked, the closest ones first.
func fairEscape(w *world) (isThere, isAlive bool) {
	var safe []int
	from := w.cellOf(w.player.place)
	for i := range w.w * w.h {
		if w.extras.aim[i] == 0 && !w.isSolid(i) && !w.isBossBody(i) && w.distance(i, from) <= 6 {
			safe = append(safe, i)
		}
	}
	slices.SortStableFunc(safe, func(a, b int) int { return w.distance(a, from) - w.distance(b, from) })
	for _, target := range safe {
		there, alive := fairWalk(w.clone(), target)
		isThere = isThere || there
		if alive {
			return true, true
		}
	}
	return isThere, false
}

// fairCalm takes away belts and ice.
func fairCalm(w *world) {
	for i, g := range w.extras.ground {
		if g == groundIce || g == groundBeltLeft || g == groundBeltRight {
			w.extras.ground[i] = groundPlain
		}
	}
}

// fairNoBombs takes away the bombs, which an attack can set off.
func fairNoBombs(w *world) {
	w.bombs, w.bombGrid = [maxBombs + maxSlag]bomb{}, [maxCells]uint8{}
}

// fairEscapes reports whether there is a way out after a change to the world.
func fairEscapes(w *world, change func(*world)) bool {
	c := w.clone()
	change(c)
	_, isAlive := fairEscape(c)
	return isAlive
}

func TestBossFairness(t *testing.T) {
	states := 1000
	if testing.Short() {
		states = 100
	}
	for world := 1; world <= numWorlds; world++ {
		t.Run(bosses[world].name, func(t *testing.T) {
			t.Parallel()
			rng := rand.New(rand.NewPCG(uint64(world), 11))
			warned, noAttack, byGround, byBombs, failed := 0, 0, 0, 0, 0
			for s := range states {
				w := fairState(t, rng, world)
				w.extras.boss.phase, w.extras.boss.left = bossMoves, 1
				isWarned := false
				for i := 0; i < bossFlashTicks+4 && !isWarned; i++ {
					w.powers.Mystery = mysteryTicks
					isWarned = len(eventsOf(w.tick(move{}), evBossWarns)) > 0
				}
				w.powers.Mystery = 0
				if !isWarned || w.isDying() {
					noAttack++
					continue
				}
				warned++
				isThere, isAlive := fairEscape(w)
				if isAlive {
					continue
				}
				switch {
				case fairEscapes(w, fairCalm):
					byGround++
				case fairEscapes(w, fairNoBombs):
					byBombs++
				default:
					if failed++; failed <= 3 {
						b := w.extras.boss
						t.Errorf("state %d: no way out (in time: %t), boss %d,%d attack %d, player %+v speed %t n %d",
							s, isThere, b.x, b.y, b.attack, w.player.place, w.powers.Speed, w.n)
					}
				}
			}
			t.Logf("%d warnings, %d states without one; impossible only due to belts or ice: %d; only because the attack sets off a bomb: %d",
				warned, noAttack, byGround, byBombs)
			if failed > 0 {
				t.Errorf("%d attacks without a way out", failed)
			}
			if warned < states*3/4 {
				t.Errorf("only %d warnings in %d states", warned, states)
			}
		})
	}
}
