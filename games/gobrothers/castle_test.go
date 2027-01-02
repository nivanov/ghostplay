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
	"fmt"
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

// keep is a castle: ground, a bridge of 14 tiles from column 20 over bronze,
// ground with the lever, and the Warden in column 28.
func keep(t *testing.T, world int, f form, bridge string) *world {
	t.Helper()
	row := func(s map[int]byte) string {
		b := []byte(strings.Repeat(" ", 46))
		for i, c := range s {
			b[i] = c
		}
		return string(b)
	}
	ground := strings.Repeat("#", 20)
	header := fmt.Sprintf("kind: castle\nworld: %d\nbridge: 20 10 14", world)
	lv := testLevel(t, header,
		row(map[int]byte{2: '@', 28: 'G', 36: '!'}),
		ground+bridge+ground,
		ground+strings.Repeat("^", len(bridge))+ground,
		ground+strings.Repeat("^", len(bridge))+ground)
	p := newPlayerState()
	p.form = f
	return newWorld(lv, 1, p, 1)
}

const (
	wholeBridge = "=============="
	gapBridge   = "===  ===  ====" // Only for the parser of gaps.
	thresher    = "=== ==== ====="
	iceBridge   = "IIIIIIIIIIIIII"
)

func bridgeOf(world int) string {
	switch world {
	case 4:
		return thresher
	case 5:
		return iceBridge
	}
	return wholeBridge
}

// safe keeps the player from being hurt.
func safe(w *world) { w.p.comet = 1 << 30 }

// at puts the player on the floor of a castle, with the view as if they had
// walked there.
func at(w *world, col int) {
	place(w, col)
	w.setScroll(w.p.x - scrollLead)
	w.wake()
}

func theWarden(t *testing.T, w *world) *enemy {
	t.Helper()
	for i := range w.here().enemies {
		if e := &w.here().enemies[i]; e.kind == enemyWarden {
			return e
		}
	}
	t.Fatal("no Warden")
	return nil
}

// toTheLever runs right until the level is won, and returns all events.
func toTheLever(t *testing.T, w *world) []event {
	t.Helper()
	var all []event
	for range 3000 {
		safe(w)
		in := run
		if w.status != statusPlay {
			in = idle
		}
		all = append(all, w.tick(in)...)
		if w.status == statusWon {
			return all
		}
		if w.status == statusDead || w.status == statusDying {
			t.Fatalf("lost at column %v", tiles(w.p.x))
		}
	}
	t.Fatalf("no end; player at column %v, status %d", tiles(w.p.x), w.status)
	return nil
}

func TestLeverForEachWarden(t *testing.T) {
	for world := 1; world <= 8; world++ {
		w := keep(t, world, formSmall, bridgeOf(world))
		events := toTheLever(t, w)
		planks := strings.Count(bridgeOf(world), "=") + strings.Count(bridgeOf(world), "I")
		for kind, n := range map[eventKind]int{evLever: 1, evBridgeTile: planks, evWardenFall: 1, evBellFree: 1, evWon: 1} {
			if got := count(events, kind); got != n {
				t.Errorf("world %d: event %d %d times, want %d", world, kind, got, n)
			}
		}
		for _, e := range events {
			if e.kind == evBellFree && int(e.a) != world {
				t.Errorf("world %d: bell of world %d", world, e.a)
			}
		}
		// The time that was left at the lever is counted into points.
		counted := 0
		for _, e := range events {
			if e.kind == evTimePoint {
				counted += int(e.a)
			}
		}
		if w.time != 0 || counted < 350 || w.ps.points != counted*timePoints {
			t.Errorf("world %d: time %d, points %d", world, w.time, w.ps.points)
		}
	}
}

// fiveSparks stands at the start of the bridge and throws until the Warden has
// taken 5 sparks.
func fiveSparks(t *testing.T, w *world) []event {
	t.Helper()
	at(w, 21)
	var all []event
	for i := range 3000 {
		safe(w)
		all = append(all, w.tick(action{run: i%10 == 0})...)
		if count(all, evWardenHit) == wardenSparks {
			return all
		}
	}
	t.Fatalf("%d hits", count(all, evWardenHit))
	return nil
}

func TestSparksForEachWarden(t *testing.T) {
	for world := 1; world <= 7; world++ {
		w := keep(t, world, formTinder, bridgeOf(world))
		events := fiveSparks(t, w)
		if count(events, evWardenFall) != 1 || count(events, evReveal) != 0 || w.ps.points != wardenPoints {
			t.Fatalf("world %d: falls %d, points %d", world, count(events, evWardenFall), w.ps.points)
		}
		events = steps(w, idle, 200)
		if w.here().warden() >= 0 || count(events, evRing)+count(events, evSpanner) != 0 {
			t.Fatalf("world %d: the Warden is still there", world)
		}
		// The bridge stays, and the lever ends the level. A run for the gaps.
		at(w, 17)
		events = toTheLever(t, w)
		if count(events, evWardenFall) != 0 || count(events, evBellFree) != 1 {
			t.Fatalf("world %d: falls %d", world, count(events, evWardenFall))
		}
	}
}

func TestTheHush(t *testing.T) {
	w := keep(t, 8, formTinder, wholeBridge)
	events := fiveSparks(t, w)
	e := theWarden(t, w)
	if count(events, evReveal) != 1 || count(events, evWardenFall) != 0 || e.state != stateWalking ||
		!w.here().boss.revealed || w.ps.points != 0 {
		t.Fatalf("reveals %d, falls %d, state %d", count(events, evReveal), count(events, evWardenFall), e.state)
	}
	events = nil
	for i := range 600 {
		safe(w)
		events = append(events, w.tick(action{run: i%10 == 0})...)
	}
	if n := count(events, evWardenHit) + count(events, evRing) + count(events, evSpanner); n != 0 || theWarden(t, w).n != wardenSparks {
		t.Fatalf("the empty bell still takes hits or attacks: %d", n)
	}
	if count(events, evSparkEnd) == 0 {
		t.Fatal("sparks do not end on the bell")
	}
	at(w, 17)
	events = toTheLever(t, w)
	if count(events, evWardenFall) != 1 || count(events, evBellFree) != 1 {
		t.Fatal("the lever does not drop the bell")
	}
}

func TestBridgeOpens(t *testing.T) {
	w := keep(t, 1, formSmall, gapBridge)
	at(w, 36)
	w.tick(idle)
	if w.status != statusLever {
		t.Fatalf("status %d", w.status)
	}
	var cols []int
	var ticks []int
	for i := 1; i <= 100; i++ {
		for _, e := range w.tick(run) {
			if e.kind == evBridgeTile {
				cols, ticks = append(cols, int(e.x)/tileUnits), append(ticks, i)
			}
		}
	}
	want := []int{33, 32, 31, 30, 27, 26, 25, 22, 21, 20}
	if !slices.Equal(cols, want) {
		t.Fatalf("columns %v", cols)
	}
	for i, n := range ticks {
		if n != (i+1)*bridgeTileTicks {
			t.Fatalf("tile %d falls at tick %d", i, n)
		}
	}
	if w.p.midX()>>16 != 36 {
		t.Fatal("the player moved")
	}
}

func TestLeverInTheAir(t *testing.T) {
	w := keep(t, 1, formSmall, wholeBridge)
	at(w, 36)
	w.here().setTile(36, 7, tileLever)
	w.here().setTile(36, 9, tileAir)
	w.p.y, w.p.onGround = 8*tileSize, false
	w.tick(idle)
	steps(w, idle, 60)
	if w.p.y != 10*tileSize {
		t.Fatalf("the player hangs at %v", tiles(w.p.y))
	}
}

func TestTouchHurts(t *testing.T) {
	w := keep(t, 1, formBig, wholeBridge)
	at(w, 21)
	e := theWarden(t, w)
	w.p.x = e.x
	if events := w.tick(idle); count(events, evHit) != 1 {
		t.Fatal("a touch does not hurt")
	}
}

// watch stands left of the bridge, out of reach, and returns the events of n
// ticks by tick.
func watch(w *world, n int) [][]event {
	at(w, 16)
	w.setScroll(20 * tileSize)
	w.p.x = w.scroll
	all := make([][]event, n)
	for i := range all {
		safe(w)
		all[i] = slices.Clone(w.tick(idle))
	}
	return all
}

// ticksWith returns the ticks in which an event of the kind happened.
func ticksWith(all [][]event, kind eventKind) []int {
	var ticks []int
	for i, events := range all {
		for range count(events, kind) {
			ticks = append(ticks, i)
		}
	}
	return ticks
}

func TestDimmerRings(t *testing.T) {
	w := keep(t, 1, formSmall, wholeBridge)
	heights := map[int]bool{}
	var ticks []int
	open := 0
	at(w, 16)
	w.setScroll(20 * tileSize)
	w.p.x = w.scroll
	for i := range 20 * dimmerRingTicks {
		safe(w)
		if w.mouthOpen() {
			open++
		}
		for _, e := range w.tick(idle) {
			switch e.kind {
			case evRing:
				ticks = append(ticks, i)
				heights[int(e.b)] = true
				if int(e.y) != 10*tileUnits-ringHeights[e.b] || e.a != -1 {
					t.Fatalf("ring of height %d at %d going %d", e.b, e.y, e.a)
				}
			case evSpanner:
				t.Fatal("Dimmer throws")
			}
		}
	}
	if len(heights) != 3 || len(ticks) != 20 || open != 20*mouthTicks {
		t.Fatalf("heights %v, %d rings, mouth open %d ticks", heights, len(ticks), open)
	}
	for i := 1; i < len(ticks); i++ {
		if ticks[i]-ticks[i-1] != dimmerRingTicks {
			t.Fatalf("%d ticks between rings", ticks[i]-ticks[i-1])
		}
	}
}

func TestRingHeights(t *testing.T) {
	// Which player is hit by which height: small, big, big and ducking.
	want := [3][3]bool{{true, true, true}, {false, true, false}, {false, false, false}}
	for h, hit := range want {
		for i, height := range [3]int{smallHeight, bigHeight, duckHeight} {
			floor := 10 * tileSize
			ring := body{x: 0, y: floor - ringHeights[h]*unit, w: ringWidth, h: ringHeight}
			p := body{x: 0, y: floor, w: playerWidth, h: height}
			if ring.overlaps(&p) != hit[i] {
				t.Errorf("height %d, player %d: hit %v", h, i, !hit[i])
			}
		}
	}
}

func TestRingsFromOutside(t *testing.T) {
	w := keep(t, 1, formSmall, wholeBridge)
	// The bridge starts in column 20, the Warden is in column 28 and out of view.
	w.here().enemies[0].homeX, w.here().enemies[0].x = 33*tileSize, 33*tileSize
	w.p.x = (20-ringStartTiles)*tileSize - w.p.w/2 - 1
	if events := w.tick(idle); count(events, evRing) != 0 {
		t.Fatal("a ring before 12 tiles")
	}
	w.p.x++
	events := w.tick(idle)
	if count(events, evRing) != 1 {
		t.Fatal("no ring from 12 tiles on")
	}
	s := w.here().shots[0]
	if s.vx != -ringSpeed || abs(s.x-w.scroll-viewTiles*tileSize) > unit || s.y-s.h/2 != w.p.y-w.p.h/2 {
		t.Fatalf("ring at %d,%d going %d", s.x, s.y, s.vx)
	}
	all := 0
	for range dimmerRingTicks {
		safe(w)
		all += count(w.tick(idle), evRing)
	}
	if all != 1 {
		t.Fatalf("%d rings in the next %d ticks", all, dimmerRingTicks)
	}
	// A ring hurts.
	w = keep(t, 1, formBig, wholeBridge)
	at(w, 10)
	if count(steps(w, idle, 200), evHit) != 1 {
		t.Fatal("the ring from outside does not hit")
	}
}

func TestNoRingsFromOutsideForSlagg(t *testing.T) {
	w := keep(t, 6, formSmall, wholeBridge)
	at(w, 10)
	if count(steps(w, idle, 400), evRing) != 0 {
		t.Fatal("Slagg breathes")
	}
}

func TestAttacks(t *testing.T) {
	// Slagg: spanners in arcs, 60 to 180 ticks between the attacks.
	w := keep(t, 6, formSmall, wholeBridge)
	all := watch(w, 2000)
	if len(ticksWith(all, evRing)) != 0 {
		t.Fatal("Slagg breathes")
	}
	var starts []int
	last := -100
	for _, i := range ticksWith(all, evSpanner) {
		if i-last != tinkerBurstGap {
			starts = append(starts, i)
		}
		last = i
	}
	if len(starts) < 10 {
		t.Fatalf("%d attacks", len(starts))
	}
	for i := 1; i < len(starts); i++ {
		if d := starts[i] - starts[i-1]; d < tinkerThrowMin || d > tinkerThrowMax {
			t.Fatalf("%d ticks between attacks", d)
		}
	}
	// Gale: a ring and spanners in turn.
	w = keep(t, 7, formSmall, wholeBridge)
	all = watch(w, 6*dimmerRingTicks+10)
	rings, throws := ticksWith(all, evRing), ticksWith(all, evSpanner)
	if len(rings) != 3 {
		t.Fatalf("%d rings", len(rings))
	}
	for i := range rings {
		if i > 0 && rings[i]-rings[i-1] != 2*dimmerRingTicks {
			t.Fatalf("rings at %v", rings)
		}
		if !slices.ContainsFunc(throws, func(n int) bool { return n == rings[i]+dimmerRingTicks+1 }) {
			t.Fatalf("no spanner between the rings: %v %v", rings, throws)
		}
	}
	// The Hush: both together.
	w = keep(t, 8, formSmall, wholeBridge)
	all = watch(w, 3*dimmerRingTicks+10)
	rings, throws = ticksWith(all, evRing), ticksWith(all, evSpanner)
	for _, n := range rings {
		if !slices.Contains(throws, n+1) {
			t.Fatalf("ring without spanner: %v %v", rings, throws)
		}
	}
	if len(rings) != 3 {
		t.Fatalf("%d rings", len(rings))
	}
}

func TestSpannerArc(t *testing.T) {
	w := keep(t, 6, formSmall, wholeBridge)
	at(w, 21)
	e := theWarden(t, w)
	w.throwArc(e)
	s := w.here().shots[0]
	if s.kind != shotSpanner || s.vx > -spannerSpeedX || s.vx < -2*spannerSpeedX || s.vy != -spannerJump || s.y != e.y-e.h {
		t.Fatalf("spanner %+v", s)
	}
}

func TestGloamDarkness(t *testing.T) {
	w := keep(t, 3, formSmall, wholeBridge)
	at(w, 16)
	w.setScroll(20 * tileSize)
	w.p.x = w.scroll
	dark, rings := 0, 0
	for range 3*dimmerRingTicks + 100 {
		safe(w)
		rings += count(w.tick(idle), evRing)
		if w.dark() {
			dark++
		}
	}
	if rings != 3 || dark != rings*lampsOutTicks {
		t.Fatalf("%d rings, dark for %d ticks", rings, dark)
	}
	if keep(t, 1, formSmall, wholeBridge).dark() {
		t.Fatal("dark")
	}
}

func TestWardenWalksAndHops(t *testing.T) {
	for _, world := range []int{1, worldBrine, 4} {
		w := keep(t, world, formSmall, bridgeOf(world))
		lo, hi, top := 100*tileSize, 0, 100*tileSize
		var hops []int
		at(w, 16)
		for i := range 3000 {
			safe(w)
			w.p.x = w.scroll
			w.setScroll(20 * tileSize)
			if count(w.tick(idle), evWardenHop) > 0 {
				hops = append(hops, i)
			}
			e := theWarden(t, w)
			lo, hi, top = min(lo, e.x), max(hi, e.x), min(top, e.y)
		}
		// 4 tiles to the left of column 28, and back.
		if lo > 24*tileSize || lo <= 24*tileSize-wardenSpeed || hi < 28*tileSize || hi >= 28*tileSize+wardenSpeed {
			t.Errorf("world %d: walks from %v to %v", world, tiles(lo), tiles(hi))
		}
		height := tiles(10*tileSize - top)
		switch {
		case world == worldBrine:
			if height < 3.4 || height > 3.6 {
				t.Errorf("Brine hops %v tiles", height)
			}
		case height < 1.4 || height > 1.6:
			t.Errorf("world %d hops %v tiles", world, height)
		}
		air := 2 * wardenHop / enemyGravity
		if world == worldBrine {
			air = 2 * brineHop / enemyGravity
		}
		for i := 1; i < len(hops); i++ {
			if d := hops[i] - hops[i-1] - air; d < wardenHopMin-2 || d > wardenHopMax+2 {
				t.Errorf("world %d: %d ticks on the ground", world, d)
			}
		}
		if len(hops) < 10 {
			t.Errorf("world %d: %d hops", world, len(hops))
		}
	}
}

// A small player runs below a hop of Brine.
func TestBelowBrine(t *testing.T) {
	w := keep(t, worldBrine, formSmall, wholeBridge)
	at(w, 22)
	e := theWarden(t, w)
	e.x, e.y, e.vy, e.phase = 24*tileSize, 10*tileSize, -brineHop, 1
	w.p.vx = runSpeed
	for range 100 {
		w.tick(run)
		e = theWarden(t, w)
		if w.status != statusPlay {
			t.Fatalf("hit at column %v", tiles(w.p.x))
		}
		if w.p.x > e.x+e.w {
			return
		}
	}
	t.Fatal("did not pass")
}

func TestIceBridge(t *testing.T) {
	w := keep(t, 5, formSmall, iceBridge)
	at(w, 21)
	w.tick(right)
	if w.p.vx != walkAccel/iceDivisor {
		t.Fatalf("speed %d on the ice bridge", w.p.vx)
	}
}

// loopWorld has a part in the columns 20 to 36, with 2 or 3 ways: floors in the
// rows 10, 7 and 4. Clods walk in and after the part.
func loopWorld(t *testing.T, ways string, right int) *world {
	t.Helper()
	floor := func(from, to int) string {
		return strings.Repeat(" ", from) + strings.Repeat("=", to-from)
	}
	header := fmt.Sprintf("loop: 20 36 at 24 right %d ways %s", right, ways)
	lv := testLevel(t, header,
		floor(16, 52),
		"",
		"",
		floor(16, 52),
		"",
		"  @                              c              c            c",
		strings.Repeat("#", 120),
		strings.Repeat("#", 120),
		strings.Repeat("#", 120))
	return newWorld(lv, 1, newPlayerState(), 1)
}

// walkLoop walks from column 18 on a floor until the part is left or comes
// again.
func walkLoop(t *testing.T, w *world, row int) []event {
	t.Helper()
	w.p.y, w.p.vy, w.p.onGround = row*tileSize, 0, true
	var all []event
	for range 2000 {
		safe(w)
		all = append(all, w.tick(right)...)
		if count(all, evLoopBack) > 0 || w.p.midX() >= 37*tileSize {
			return all
		}
	}
	t.Fatalf("stuck at column %v", tiles(w.p.x))
	return nil
}

func eventOf(t *testing.T, events []event, kind eventKind) event {
	t.Helper()
	i := slices.IndexFunc(events, func(e event) bool { return e.kind == kind })
	if i < 0 || count(events, kind) != 1 {
		t.Fatalf("event %d %d times", kind, count(events, kind))
	}
	return events[i]
}

func TestLoopWithTwoWays(t *testing.T) {
	w := loopWorld(t, "3-6 7-9 notes 3 5", 1)
	enemies := 0
	for range 6 {
		at(w, 18)
		events := walkLoop(t, w, 10) // The lower way is wrong.
		if n := eventOf(t, events, evDoorNote).a; n != 3 {
			t.Fatalf("note %d at the entrance", n)
		}
		if n := eventOf(t, events, evLoopWrong).a; n != 5 {
			t.Fatalf("note %d at the door", n)
		}
		if e := eventOf(t, events, evLoopBack); e.b != 16 || count(events, evLoopRight) != 0 {
			t.Fatalf("set back by %d", e.b)
		}
		if w.p.midX()>>16 != 20 {
			t.Fatalf("now in column %d", w.p.midX()>>16)
		}
		if enemies != 0 && len(w.here().enemies) > enemies {
			t.Fatalf("%d enemies, before %d", len(w.here().enemies), enemies)
		}
		enemies = len(w.here().enemies)
	}
	at(w, 18)
	events := walkLoop(t, w, 7)
	if eventOf(t, events, evLoopRight).a != 3 || count(events, evLoopBack)+count(events, evLoopWrong) != 0 {
		t.Fatal("the right way is wrong")
	}
	// A way that was left on the right side does not come again.
	at(w, 18)
	if events = walkLoop(t, w, 10); len(events) > 0 && count(events, evLoopWrong)+count(events, evLoopBack) != 0 {
		t.Fatal("the loop is still there")
	}
}

func TestLoopWithThreeWays(t *testing.T) {
	for right := 1; right <= 3; right++ {
		for way, row := range []int{4, 7, 10} {
			w := loopWorld(t, "0-3 4-6 7-9", right)
			at(w, 18)
			events := walkLoop(t, w, row)
			back := count(events, evLoopBack)
			if wrong := way+1 != right; back != btoi(wrong) || count(events, evLoopWrong) != btoi(wrong) ||
				count(events, evLoopRight) != btoi(!wrong) || count(events, evDoorNote) != 0 {
				t.Fatalf("right %d, way %d: set back %d times", right, way+1, back)
			}
		}
	}
}

func btoi(b bool) int {
	if b {
		return 1
	}
	return 0
}

func TestWayOf(t *testing.T) {
	ways := [][2]int{{1, 2}, {5, 6}, {8, 9}}
	for row, want := range map[int]int{0: 0, 2: 0, 3: 0, 4: 1, 6: 1, 7: 1, 9: 2, 12: 2} {
		if got := wayOf(ways, row); got != want {
			t.Errorf("row %d: way %d, want %d", row, got, want)
		}
	}
}

func TestLoopChoosesAgain(t *testing.T) {
	w := loopWorld(t, "3-6 7-9", 1)
	at(w, 18)
	safe(w)
	until(t, w, right, 2000, func() bool { return w.p.midX() >= 25*tileSize })
	until(t, w, left, 2000, func() bool { return w.p.midX() < 23*tileSize })
	w.p.y = 7 * tileSize
	events := walkLoop(t, w, 7)
	if count(events, evLoopRight) != 1 || count(events, evLoopBack) != 0 {
		t.Fatal("the way was not chosen again")
	}
}

// Nothing in the view moves relative to the player when a part comes again.
func TestSetBackKeepsThePicture(t *testing.T) {
	w := loopWorld(t, "3-6 7-9", 1)
	at(w, 36)
	a := w.here()
	a.shots = append(a.shots, shot{kind: shotRing, body: body{x: 38 * tileSize, y: 5 * tileSize}})
	a.items = append(a.items, item{kind: itemTinder, body: body{x: 34 * tileSize, y: 10 * tileSize}})
	a.loops[0] = loopWrong
	type seen struct {
		kind enemyKind
		x, y int
	}
	view := func() (all []seen) {
		for _, e := range w.here().enemies {
			if e.state != stateAsleep {
				all = append(all, seen{e.kind, e.x - w.scroll, e.y})
			}
		}
		return all
	}
	before, p, ring, jar := view(), w.p.x-w.scroll, a.shots[0].x-w.p.x, a.items[0].x-w.p.x
	x := w.p.x
	w.updateLoops()
	a = w.here()
	if len(before) == 0 || !slices.Equal(before, view()) {
		t.Fatalf("enemies before %v, after %v", before, view())
	}
	if x-w.p.x != 16*tileSize || w.p.x-w.scroll != p || a.shots[0].x-w.p.x != ring || a.items[0].x-w.p.x != jar {
		t.Fatal("something moved")
	}
	// The part ahead is as in the map.
	for _, e := range a.enemies {
		if e.state == stateAsleep && (e.x != e.homeX || e.x-w.scroll < wakeDistance) {
			t.Fatalf("asleep at %v", tiles(e.x))
		}
	}
	// The clone has its own stages.
	c := w.clone()
	a.loops[0] = loopDone
	if c.here().loops[0] == loopDone {
		t.Fatal("shared stages")
	}
}

// An enemy that is taken from the map again is set up as at the start.
func TestSetBackSettlesEnemies(t *testing.T) {
	lv := testLevel(t, "loop: 20 36 at 24 right 1 ways 3-6 7-9",
		strings.Repeat(" ", 45)+"k",
		"  @",
		strings.Repeat("#", 45)+"^"+strings.Repeat("#", 20))
	w := newWorld(lv, 1, newPlayerState(), 1)
	want := w.here().enemies[0]
	w.p.x, w.scroll = 36*tileSize, 29*tileSize
	w.here().loops[0] = loopWrong
	w.updateLoops()
	got := w.here().enemies[0]
	if got.n != want.n || got.homeY != want.homeY || got.y != want.y || !got.hidden() {
		t.Errorf("surface %d, want %d; y %d, want %d", got.n/unit, want.n/unit, got.y/unit, want.y/unit)
	}
}
