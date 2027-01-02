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

// one returns a world with a single awake enemy of a kind, out of its hiding
// place, with its feet at a column and the lower edge of a row.
func one(t *testing.T, kind enemyKind, col, row int, lower ...string) (*world, *enemy) {
	t.Helper()
	if len(lower) == 0 {
		lower = []string{"  @", floor}
	}
	w := testWorld(t, formSmall, lower...)
	w.here().enemies = nil
	e := w.addEnemy(kind, col*tileSize, (row+1)*tileSize, -1)
	switch kind {
	case enemyEel:
		e.n = e.h
	case enemyEmber:
		e.phase, e.vy = 1, -spannerGravity // Still in the air for a while.
	}
	return w, e
}

var allKinds = []struct {
	kind                     enemyKind
	stomp                    enemyState // State after a stomp; stateWalking with hurts: it can't be stomped.
	points                   int        // For a stomp, else for a flip.
	hurts                    bool       // A stomp hurts the player.
	spark, shell, comet, hit bool       // It dies from these; hit is a bumped block.
	sparkEnds                bool
}{
	{enemySkipSlate, stateWalking, 400, false, true, true, true, true, true},
	{enemySkipAmber, stateWalking, 400, false, true, true, true, true, true},
	{enemyBeetle, stateShell, 100, false, false, true, true, true, true},
	{enemyEel, stateWalking, 200, true, true, true, true, true, true},
	{enemyTinker, stateFlipped, 1000, false, true, true, true, true, true},
	{enemyMagpie, stateFlipped, 800, false, true, true, true, true, true},
	{enemyBurr, stateWalking, 200, true, true, true, true, true, true},
	{enemyKettle, stateFlipped, 200, false, false, true, true, true, true},
	{enemyJelly, stateWalking, 200, true, true, true, true, true, true},
	{enemyDartSlate, stateFlipped, 200, false, true, true, true, true, true},
	{enemyDartAmber, stateFlipped, 200, false, true, true, true, true, true},
	{enemyEmber, stateWalking, 0, true, false, false, false, false, false},
}

func TestEnemiesAgainstEverything(t *testing.T) {
	for _, c := range allKinds {
		name := enemyInfos[c.kind].name

		w, _ := one(t, c.kind, 10, 7)
		onto(t, w)
		e := w.here().enemies[0]
		if c.hurts {
			if w.status != statusDying {
				t.Errorf("%s: a stomp does not hurt", name)
			}
		} else {
			unwound := c.kind == enemySkipSlate && e.kind == enemyRolySlate || c.kind == enemySkipAmber && e.kind == enemyRolyAmber
			skip := c.kind == enemySkipSlate || c.kind == enemySkipAmber
			if e.state != c.stomp || w.ps.points != c.points || skip != unwound || w.p.vy != -stompBounce {
				t.Errorf("%s: stomp gives state %d, %d points, kind %s", name, e.state, w.ps.points, e.info().name)
			}
		}

		w, ep := one(t, c.kind, 10, 7)
		s := shot{kind: shotSpark, body: ep.body}
		s.vx = sparkSpeed
		w.here().shots = []shot{s}
		w.hits()
		e = w.here().enemies[0]
		ends := w.here().shots[0].kind == shotGone
		if (e.state == stateFlipped) != c.spark || ends != c.sparkEnds || c.spark && w.ps.points != c.points {
			t.Errorf("%s: spark gives state %d, ends %v, %d points", name, e.state, ends, w.ps.points)
		}

		w, ep = one(t, c.kind, 10, 7)
		sh := w.addEnemy(enemyRolySlate, 0, 0, 1)
		ep = &w.here().enemies[0]
		sh.body, sh.state, sh.n = ep.body, stateKicked, shellSeries
		w.hits()
		e = w.here().enemies[0]
		if (e.state == stateFlipped) != c.shell || c.shell && w.ps.points != 500 {
			t.Errorf("%s: shell gives state %d, %d points", name, e.state, w.ps.points)
		}

		w, ep = one(t, c.kind, 10, 7)
		w.p.comet = cometTicks
		w.p.x, w.p.y, w.p.onGround = ep.x, ep.y, true
		w.hits()
		e = w.here().enemies[0]
		if (e.state == stateFlipped) != c.comet || w.status != statusPlay || c.comet && w.ps.points != c.points {
			t.Errorf("%s: comet gives state %d, %d points", name, e.state, w.ps.points)
		}

		// A brick below it is bumped.
		w, _ = one(t, c.kind, 10, 7, "          B", "", "", "  @", floor)
		hitFromBelow(w, 10, 8)
		e = w.here().enemies[0]
		if (e.state == stateFlipped) != c.hit {
			t.Errorf("%s: bumped block gives state %d", name, e.state)
		}
	}
}

func TestWheelsAndMortarsCantBeStopped(t *testing.T) {
	for _, kind := range []enemyKind{enemyWheel, enemyWheelLong, enemyMortar} {
		w, e := one(t, kind, 10, 7, "          B", "", "", "  @", floor)
		w.p.comet = cometTicks
		w.p.x, w.p.y = e.x, e.y
		w.here().shots = []shot{{kind: shotSpark, body: e.body}}
		w.hits()
		hitFromBelow(w, 10, 8)
		if w.here().enemies[0].state != stateWalking || w.here().shots[0].kind != shotSpark || w.ps.points != 0 {
			t.Errorf("%s was stopped", enemyInfos[kind].name)
		}
	}
}

// hold keeps the player where they are and unhurt while the world runs.
func hold(w *world, n int, each func(i int, events []event)) {
	p := w.p
	for i := 1; i <= n; i++ {
		w.p = p
		w.p.safe = 10
		events := w.tick(idle)
		if each != nil {
			each(i, events)
		}
	}
}

// ticksOf returns the ticks of n in which an event came.
func ticksOf(w *world, n int, kind eventKind) []int {
	var all []int
	hold(w, n, func(i int, events []event) {
		if count(events, kind) > 0 {
			all = append(all, i)
		}
	})
	return all
}

func TestSlateSkipHopsForward(t *testing.T) {
	w := testWorld(t, formSmall, "  @           F", floor)
	w.wake()
	x := w.here().enemies[0].x
	top, hops := 12*tileSize, 0
	hold(w, 120, func(_ int, events []event) {
		top = min(top, w.here().enemies[0].y)
		hops += count(events, evSkipHop)
	})
	e := w.here().enemies[0]
	if hops < 3 || x-e.x != 120*enemySpeed || 12*tileSize-top < tileSize/2 {
		t.Errorf("%d hops, moved %d units, rose %d", hops, (x-e.x)/unit, (12*tileSize-top)/unit)
	}
}

func TestAmberSkipFliesOverFourTiles(t *testing.T) {
	w := testWorld(t, formSmall, "  @           R", "", "", "", floor)
	w.wake()
	e := w.here().enemies[0]
	top, bottom, x := e.y, e.y, e.x
	hold(w, skipFlyPeriod, func(int, []event) {
		y := w.here().enemies[0].y
		top, bottom = min(top, y), max(bottom, y)
	})
	if bottom != e.y || bottom-top != 4*tileSize || w.here().enemies[0].y != e.y || w.here().enemies[0].x != x {
		t.Errorf("from %d to %d", top/unit, bottom/unit)
	}
	onto(t, w)
	hold(w, 60, nil)
	if got := w.here().enemies[0]; got.kind != enemyRolyAmber || got.y != 12*tileSize {
		t.Errorf("after the stomp: %s at %d", got.info().name, got.y/unit)
	}
}

func eelMap(t *testing.T, playerCol int) *world {
	start := strings.Repeat(" ", playerCol) + "@"
	w := testWorld(t, formSmall, "          e", "          []", start, floor)
	w.p.y = 11 * tileSize
	w.wake()
	return w
}

func TestEelTiming(t *testing.T) {
	w := eelMap(t, 2)
	e := w.here().enemies[0]
	if e.n != 0 || e.alive() || e.x+e.w/2 != 11*tileSize {
		t.Fatalf("starts %d out, at %d", e.n, e.x/unit)
	}
	var out []int
	hold(w, 2*(eelDownTicks+eelUpTicks+2*eelRiseTicks), func(int, []event) {
		out = append(out, w.here().enemies[0].n)
	})
	full := func(n int) bool { return n == e.h }
	first := slices.IndexFunc(out, full)
	hidden := 0
	for _, n := range out[:eelDownTicks] {
		if n == 0 {
			hidden++
		}
	}
	up := 0
	for _, n := range out[first:] {
		if !full(n) {
			break
		}
		up++
	}
	again := first + up + slices.IndexFunc(out[first+up:], full)
	if hidden != eelDownTicks || first+1 != eelDownTicks+eelRiseTicks || again-first != eelDownTicks+eelUpTicks+2*eelRiseTicks || up < eelUpTicks {
		t.Errorf("hidden %d, out from %d for %d, again at %d", hidden, first, up, again)
	}
}

func TestEelStaysDownNearThePlayer(t *testing.T) {
	// The center of the flue is at column 11, the middle of the player at col+0.5.
	for _, c := range []struct {
		dx, y int // Distance from the center in units, and the row below the feet.
		stays bool
	}{{0, 10, true}, {24, 12, true}, {-24, 12, true}, {25, 12, false}, {-25, 12, false}} {
		w := eelMap(t, 2)
		w.p.x, w.p.y = 11*tileSize+c.dx*unit-w.p.w/2, c.y*tileSize
		rose := ticksOf(w, 200, evEel)
		if (len(rose) == 0) != c.stays {
			t.Errorf("at %d units: rose at %v", c.dx, rose)
		}
	}
}

func TestLyingEelComesOutToTheLeft(t *testing.T) {
	lv := testLevel(t, "lying: 11 10 4", "          e", "  @", floor)
	w := newWorld(lv, 1, newPlayerState(), 1)
	e := w.here().enemies[0]
	if !e.lying || e.x != 11*tileSize || e.y-e.h/2 != 11*tileSize {
		t.Fatalf("lying %v at %d,%d", e.lying, e.x/unit, e.y/unit)
	}
	left := e.x
	hold(w, 200, func(int, []event) { left = min(left, w.here().enemies[0].x) })
	if 11*tileSize-left != e.w {
		t.Errorf("came out %d units", (11*tileSize-left)/unit)
	}
	// Standing on the flue keeps it down.
	w = newWorld(lv, 1, newPlayerState(), 1)
	w.p.x, w.p.y = 13*tileSize, 10*tileSize
	if got := ticksOf(w, 200, evEel); len(got) != 0 {
		t.Errorf("rose at %v with the player on the flue", got)
	}
}

func TestTinkerThrowsInRows(t *testing.T) {
	w := testWorld(t, formSmall, "  @         t", floor)
	w.wake()
	var throws []int
	hold(w, 1500, func(i int, events []event) {
		for range count(events, evSpanner) {
			throws = append(throws, i)
		}
		if e := w.here().enemies[0]; abs(e.x-e.homeX) > tileSize || e.dir != -1 {
			t.Fatalf("tick %d: at %d from home, looks %d", i, (e.x-e.homeX)/unit, e.dir)
		}
	})
	row, rows := 1, map[int]bool{}
	for i := 1; i < len(throws); i++ {
		switch gap := throws[i] - throws[i-1]; {
		case gap == tinkerBurstGap:
			row++
		case gap >= tinkerThrowMin && gap <= tinkerThrowMax:
			rows[row] = true
			row = 1
		default:
			t.Fatalf("gap of %d ticks", gap)
		}
	}
	if len(rows) != tinkerBurstMax || rows[tinkerBurstMax+1] {
		t.Errorf("rows of %v", rows)
	}
}

func TestSpannerFliesInAnArcAndHurts(t *testing.T) {
	w := testWorld(t, formSmall, flat...)
	w.throwSpanner(10*tileSize, 9*tileSize, -1)
	top := 9 * tileSize
	x := w.here().shots[0].x
	for range 20 {
		w.tick(idle)
		top = min(top, w.here().shots[0].y)
	}
	s := w.here().shots[0]
	if x-s.x != 20*spannerSpeedX || top >= 9*tileSize-tileSize {
		t.Errorf("moved %d, top %d", (x-s.x)/unit, top/unit)
	}
	w.here().shots[0].body = w.p.body
	w.here().shots[0].vx, w.here().shots[0].vy = 0, 0
	if count(w.tick(idle), evLostLife) != 1 {
		t.Error("the spanner does not hurt")
	}
}

func TestTinkerHopsBetweenPlatforms(t *testing.T) {
	w := testWorld(t, formSmall, "          =====", "", "", "", "  @         t", floor)
	w.wake()
	seen := map[int]bool{}
	hold(w, 1500, func(int, []event) {
		if e := w.here().enemies[0]; e.phase == 0 && w.here().supported(&e.body) {
			seen[e.y/tileSize] = true
		}
	})
	if !seen[12] || !seen[7] || len(seen) != 2 {
		t.Errorf("stood on rows %v", seen)
	}
}

func TestTinkerSeeksAfter30Seconds(t *testing.T) {
	w := testWorld(t, formSmall, "  @           t", floor)
	w.wake()
	hold(w, tinkerSeekTicks, nil)
	e := w.here().enemies[0]
	if abs(e.x-e.homeX) > tileSize {
		t.Fatalf("left home early: %d", (e.x-e.homeX)/unit)
	}
	hold(w, 240, nil)
	if got := w.here().enemies[0]; e.x-got.x < 5*tileSize {
		t.Errorf("walked %d units toward the player", (e.x-got.x)/unit)
	}
}

// magpieWorld is a long floor with a Magpie that starts above the player.
func magpieWorld(t *testing.T) *world {
	w := testWorld(t, formSmall, "  M", "", "", "", "", "", "", "", "  @", strings.Repeat("#", 80))
	w.wake()
	return w
}

func TestMagpieDropsAtMostThreeBurrs(t *testing.T) {
	w := magpieWorld(t)
	// Burrs would roll away: they stay here as they are.
	var drops []int
	hold(w, 1000, func(i int, events []event) {
		if count(events, evMagpie) > 0 {
			drops = append(drops, i)
		}
		es := w.here().enemies
		for j := range es {
			if es[j].kind == enemyBurr {
				es[j].x, es[j].dir = 20*tileSize+j*2*tileSize, -1
				es[j].y, es[j].phase = 12*tileSize, 0
			}
		}
	})
	if !slices.Equal(drops, []int{150, 300, 450}) {
		t.Errorf("dropped at %v", drops)
	}
}

func TestMagpieFollows(t *testing.T) {
	w := magpieWorld(t)
	y := w.here().enemies[0].y
	for range 400 {
		w.p.safe = 10
		w.tick(run)
		m := w.here().enemies[0]
		if m.y != y || m.x < w.scroll-magpieBehind {
			t.Fatalf("at %d,%d, scroll %d", m.x/unit, m.y/unit, w.scroll/unit)
		}
	}
	if m := w.here().enemies[0]; abs(m.midX()-w.p.midX()) > 4*tileSize {
		t.Errorf("%d units from the player", (m.midX()-w.p.midX())/unit)
	}
}

func TestMagpieComesBack(t *testing.T) {
	w := magpieWorld(t)
	w.flip(&w.here().enemies[0], 0)
	back := 0
	hold(w, magpieReturn+5, func(i int, _ []event) {
		e := w.here().enemies[0]
		if back == 0 && e.kind == enemyMagpie && e.state == stateWalking {
			back = i
		}
	})
	if back != magpieReturn {
		t.Errorf("back after %d ticks", back)
	}
}

func TestMagpieLeavesBeforeTheEnd(t *testing.T) {
	w := magpieWorld(t)
	end := w.here().enemies[0].n
	if end != (w.here().def.width-1)*tileSize {
		t.Fatalf("end at %d", end/unit)
	}
	w.p.x = end - magpieLeave - w.p.w/2 - unit
	w.setScroll(w.p.x - scrollLead)
	hold(w, 5, nil)
	if w.here().enemies[0].phase != 0 {
		t.Fatal("left too early")
	}
	w.p.x = end - magpieLeave
	hold(w, 400, nil)
	if len(w.here().enemies) != 0 {
		t.Error("it stays")
	}
}

func TestBurrRollsTowardThePlayer(t *testing.T) {
	for _, col := range []int{1, 12} {
		w, _ := one(t, enemyBurr, 8, 6, "  @", floor)
		w.p.x = col * tileSize
		landed := ticksOf(w, 60, evBurrLand)
		e := w.here().enemies[0]
		if len(landed) != 1 || e.dir != sign(col-8) || sign(e.x-8*tileSize) != e.dir || e.y != 12*tileSize {
			t.Errorf("player at %d: landed %v, dir %d", col, landed, e.dir)
		}
	}
}

func mortarWorld(t *testing.T) *world {
	w := testWorld(t, formSmall, "          u", "", "  @", floor)
	w.wake()
	return w
}

func TestMortar(t *testing.T) {
	w := mortarWorld(t)
	if len(w.here().enemies) != 1 || w.here().enemies[0].kind != enemyMortar {
		t.Fatalf("enemies %+v", w.here().enemies)
	}
	shots := ticksOf(w, 3000, evKettle)
	for i := 1; i < len(shots); i++ {
		if gap := shots[i] - shots[i-1]; gap < mortarMin || gap > mortarMax {
			t.Errorf("gap of %d ticks", gap)
		}
	}
	if len(shots) < 10 || shots[0] < mortarMin {
		t.Errorf("shot at %v", shots)
	}
	// Never within 2 tiles, on both sides.
	for _, d := range []int{-2, 0, 2} {
		w = mortarWorld(t)
		w.p.x = (10+d)*tileSize + (tileSize-w.p.w)/2
		w.p.y = 10 * tileSize
		if got := ticksOf(w, 1000, evKettle); len(got) != 0 {
			t.Errorf("%d tiles away: shot at %v", d, got)
		}
	}
}

func TestKettleFliesStraightAndIsRemoved(t *testing.T) {
	for _, dir := range []int{-1, 1} {
		w, e := one(t, enemyKettle, 10, 5)
		e.dir = dir
		x, y := e.x, e.y
		w.tick(idle)
		if got := w.here().enemies[0]; got.x-x != dir*kettleSpeed || got.y != y {
			t.Errorf("moved %d, %d", got.x-x, got.y-y)
		}
		steps(w, idle, 600)
		if len(w.here().enemies) != 0 {
			t.Errorf("direction %d: it is still there", dir)
		}
	}
}

func waterWorld(t *testing.T, things ...string) *world {
	lv := testLevel(t, "water: 0 59 2", things...)
	w := newWorld(lv, 1, newPlayerState(), 1)
	w.wake()
	return w
}

func TestJellySinksAndPushes(t *testing.T) {
	w := waterWorld(t, "          j", "", "", "", "", "", "  @", floor)
	e := w.here().enemies[0]
	w.tick(idle)
	if got := w.here().enemies[0]; got.y-e.y != jellySink || got.x != e.x {
		t.Fatalf("sinks %d", got.y-e.y)
	}
	pushed := 0
	hold(w, 1000, func(_ int, events []event) {
		j := w.here().enemies[0]
		if j.phase == 1 && count(events, evJelly) == 0 {
			pushed++
			if j.vx != -jellyPush || j.vy > 0 {
				t.Fatalf("pushes %d,%d", j.vx, j.vy)
			}
		}
		if j.y-j.h < surfaceRow*tileSize || j.y > 12*tileSize {
			t.Fatalf("at %d", j.y/unit)
		}
	})
	if pushed < jellyPushTicks {
		t.Errorf("pushed for %d ticks", pushed)
	}
}

func TestDarts(t *testing.T) {
	for thing, speed := range map[string]int{"d": dartSlate, "D": dartAmber} {
		w := waterWorld(t, "              "+thing, "", "", "  @", floor)
		e := w.here().enemies[0]
		if e.leaps {
			t.Fatal("leaps in water")
		}
		top, bottom := e.y, e.y
		hold(w, dartWaveTicks, func(int, []event) {
			y := w.here().enemies[0].y
			top, bottom = min(top, y), max(bottom, y)
		})
		if got := w.here().enemies[0]; e.x-got.x != dartWaveTicks*speed || bottom-e.y != dartWave || e.y-top != dartWave {
			t.Errorf("%s: moved %d, from %d to %d", thing, (e.x-got.x)/unit, (top-e.y)/unit, (bottom-e.y)/unit)
		}
	}
}

func TestDartLeapsOutOfTheWater(t *testing.T) {
	w := testWorld(t, formSmall, "              d", "", "", "", "  @", floor)
	w.wake()
	e := w.here().enemies[0]
	if !e.leaps || e.alive() {
		t.Fatalf("%+v", e)
	}
	top := e.y
	var starts []int
	hold(w, 500, func(i int, _ []event) {
		got := w.here().enemies[0]
		top = min(top, got.y)
		if got.phase == 1 && got.clock == 0 {
			starts = append(starts, i)
		}
	})
	if e.homeY != 8*tileSize || top < e.homeY || top > e.homeY+unit*4 || len(starts) < 3 || starts[2]-starts[1] != leapPeriod {
		t.Errorf("top %d, home %d, starts %v", top/unit, e.homeY/unit, starts)
	}
}

func TestEmber(t *testing.T) {
	w := testWorld(t, formSmall, "          k", "  @", "##########^^##")
	w.wake()
	surface := 12 * tileSize
	if e := w.here().enemies[0]; e.n != surface || e.alive() {
		t.Fatalf("surface %d, alive %v", e.n/unit, e.alive())
	}
	var jumps []int
	heights := map[int]bool{}
	top := surface
	hold(w, 60*emberPeriod, func(i int, events []event) {
		e := w.here().enemies[0]
		top = min(top, e.y)
		if count(events, evEmber) > 0 {
			jumps = append(jumps, i)
		}
		if e.phase == 0 && top < surface {
			h := surface - top
			if h < emberLow*tileSize-tileSize/4 || h > emberHigh*tileSize+leapGravity {
				t.Fatalf("jumps %d units high", h/unit)
			}
			heights[(h+tileSize/2)/tileSize] = true
			top = surface
		}
	})
	for i := 1; i < len(jumps); i++ {
		if jumps[i]-jumps[i-1] != emberPeriod {
			t.Fatalf("jumps at %v", jumps)
		}
	}
	if len(heights) != emberHigh-emberLow+1 || jumps[0] < 30 {
		t.Errorf("heights %v, first jump at %d", heights, jumps[0])
	}
}

func TestSparkwheel(t *testing.T) {
	for _, c := range []struct {
		thing, options string
		sparks, turn   int
		way            int
	}{{"w", "", 6, 180, 1}, {"W", "", 12, 180, 1}, {"w", " fast", 6, 120, 1}, {"W", " fast reverse", 12, 120, -1}} {
		header := ""
		if c.options != "" {
			header = "wheel: 14 7" + c.options
		}
		lv := testLevel(t, header, "              "+c.thing, "", "", "", "  @", floor)
		w := newWorld(lv, 1, newPlayerState(), 1)
		e := w.here().enemies[0]
		w.tick(idle)
		got := w.here().enemies[0]
		// A quarter turn later the chain points down, or up when reversed.
		hold(w, c.turn/4-1, nil)
		quarter := w.here().enemies[0]
		hold(w, c.turn*3/4, nil)
		s := quarter.wheelSpark(c.sparks - 1)
		reach := (c.sparks - 1) * wheelSparkGap
		if e.sparkCount() != c.sparks || got.phase != (360+c.way*360/c.turn)%360 || w.here().enemies[0].phase != 0 ||
			s.midX() != quarter.midX() || s.y-s.h/2-(quarter.y-quarter.h/2) != c.way*reach {
			t.Errorf("%s%s: phase %d, spark at %d,%d", c.thing, c.options, got.phase, s.x/unit, s.y/unit)
		}
	}
}

func TestSparkwheelHurtsWithItsTip(t *testing.T) {
	w := testWorld(t, formSmall, "              W", "", "", "", "  @", floor)
	w.wake()
	e := w.here().enemies[0]
	tip := e.wheelSpark(longWheelSparks - 1)
	w.p.x, w.p.y = tip.x, tip.y
	w.hits()
	if w.status != statusDying {
		t.Error("the tip does not hurt")
	}
}

func TestLongWheelStaysWhileItsChainCanReach(t *testing.T) {
	w, e := one(t, enemyWheelLong, 10, 7)
	w.scroll = e.x + dropDistance + e.reach()
	if w.removable(e) {
		t.Error("removed too early")
	}
	w.scroll++
	if !w.removable(e) {
		t.Error("not removed")
	}
}

func TestEnemiesSleepAndWake(t *testing.T) {
	things := "RFaetMudDkwWj"
	for _, c := range things {
		// The thing is in column 40 of a long floor, far from the start.
		lines := []string{strings.Repeat(" ", 40) + string(c), "", "  @", floor + floor}
		if c == 'e' {
			lines = []string{strings.Repeat(" ", 40) + "e", strings.Repeat(" ", 40) + "[]", "  @", floor + floor}
		}
		w := testWorld(t, formSmall, lines...)
		before := w.here().enemies[0]
		hold(w, 300, nil)
		if e := w.here().enemies[0]; e != before || e.state != stateAsleep {
			t.Errorf("%c: does something while asleep", c)
		}
		w.scroll = before.x - wakeDistance
		w.wake()
		if w.here().enemies[0].state != stateAsleep {
			t.Errorf("%c: woke at 18 tiles", c)
		}
		w.scroll++
		w.wake()
		if w.here().enemies[0].state != stateWalking {
			t.Errorf("%c: still asleep", c)
		}
		w.p.x, w.scroll = 60*tileSize, 55*tileSize
		hold(w, 2, nil)
		if c != 'M' && slices.ContainsFunc(w.here().enemies, func(e enemy) bool { return e.homeX == before.homeX && e.kind == before.kind }) {
			t.Errorf("%c: not removed behind the view", c)
		}
	}
}

func TestSecondQuestEnemies(t *testing.T) {
	lv := testLevel(t, "wheel: 14 7 second", "              w", "", "", "", "  @       F", floor)
	first := newWorld(lv, 1, newPlayerState(), 1)
	second := newWorld(lv, 1, newPlayerState(), 2)
	if len(first.here().enemies) != 1 || len(second.here().enemies) != 2 {
		t.Fatalf("enemies %d and %d", len(first.here().enemies), len(second.here().enemies))
	}
	walked := func(w *world) int {
		i := slices.IndexFunc(w.here().enemies, func(e enemy) bool { return e.kind == enemySkipSlate })
		x := w.here().enemies[i].x
		w.tick(idle)
		return x - w.here().enemies[i].x
	}
	if a, b := walked(first), walked(second); b != a*5/4 {
		t.Errorf("speeds %d and %d", a, b)
	}
}

func TestFlippedLeapingDartIsRemoved(t *testing.T) {
	w := testWorld(t, formSmall, "              d", "", "", "", "  @", floor)
	w.wake()
	e := &w.here().enemies[0]
	e.phase, e.y = 1, 8*tileSize
	w.flip(e, 1)
	steps(w, idle, 300)
	if n := len(w.here().enemies); n != 0 {
		t.Errorf("%d enemies, the dart is at row %d", n, w.here().enemies[0].y/tileSize)
	}
}
