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

var floor = strings.Repeat("#", 40)

// below is a map with a thing 4 rows above the feet of the start.
func below(thing string) []string { return []string{"  " + thing, "", "", "", "  @", floor} }

func TestBlocks(t *testing.T) {
	for _, c := range []struct {
		block  string
		form   form
		after  tile
		points int
		event  eventKind
		item   itemKind
	}{
		{"B", formSmall, tileBrick, 0, evBump, itemGone},
		{"B", formBig, tileAir, brickPoints, evBrickBreak, itemGone},
		{"?", formSmall, tilePlain, chimePoints, evChime, itemGone},
		{"P", formSmall, tilePlain, 0, evDrum, itemLoaf},
		{"p", formBig, tilePlain, 0, evDrum, itemTinder},
		{"s", formSmall, tilePlain, 0, evDrum, itemComet},
		{"l", formBig, tilePlain, 0, evDrum, itemHeart},
		{"h", formSmall, tilePlain, 0, evDrum, itemHeart},
		{"i", formSmall, tilePlain, chimePoints, evChime, itemGone},
		{"X", formBig, tileStone, 0, evThud, itemGone},
		{"=", formSmall, tilePlatform, 0, evThud, itemGone},
		{"#", formBig, tileGround, 0, evThud, itemGone},
	} {
		w := testWorld(t, c.form, below(c.block)...)
		events := steps(w, jump, 30)
		got := w.here().tileAt(2, 7)
		if got != c.after || w.ps.points != c.points || count(events, c.event) != 1 {
			t.Errorf("%q with form %d: tile %d, %d points, %d events", c.block, c.form, got, w.ps.points, count(events, c.event))
		}
		kind := itemGone
		if items := w.here().items; len(items) > 0 {
			kind = items[0].kind
		}
		if kind != c.item {
			t.Errorf("%q with form %d: item %d, want %d", c.block, c.form, kind, c.item)
		}
		if w.lv.areas[0].tiles[7*w.here().def.width+2] != tileChars[c.block[0]] {
			t.Errorf("%q: the tiles of the level were changed", c.block)
		}
	}
}

func TestHiddenBlockOnlyFromBelow(t *testing.T) {
	w := testWorld(t, formSmall, "  @", "  i", "", "####")
	w.p.y, w.p.onGround = 9*tileSize, false
	until(t, w, idle, 100, func() bool { return w.status == statusPlay && w.p.y > 11*tileSize })
	if w.here().tileAt(2, 10) != tileHiddenChime {
		t.Error("hit from above")
	}
}

func TestBumpMovesAndReturns(t *testing.T) {
	w := testWorld(t, formSmall, below("B")...)
	until(t, w, jump, 30, func() bool { return len(w.here().bumps) == 1 })
	highest, n := 0, 0
	for len(w.here().bumps) > 0 {
		highest = max(highest, w.here().bumps[0].offset())
		w.tick(idle)
		n++
	}
	if highest != bumpHeight || n != bumpTicks {
		t.Errorf("moved %d units for %d ticks", highest/unit, n)
	}
}

// hitFromBelow makes the player hit the block at a cell.
func hitFromBelow(w *world, col, row int) { w.hitBlock(col, row, w.ps.form != formSmall) }

func TestBrickWithManyChimes(t *testing.T) {
	w := testWorld(t, formSmall, below("m")...)
	hitFromBelow(w, 2, 7)
	for range manyChimeTicks/20 - 1 {
		steps(w, idle, 20)
		hitFromBelow(w, 2, 7)
	}
	if w.here().tileAt(2, 7) != tileBrickMany {
		t.Fatal("closed too early")
	}
	steps(w, idle, 20)
	hitFromBelow(w, 2, 7)
	hitFromBelow(w, 2, 7)
	if w.here().tileAt(2, 7) != tilePlain || w.ps.chimes != manyChimeTicks/20+1 {
		t.Errorf("tile %d with %d chimes", w.here().tileAt(2, 7), w.ps.chimes)
	}
}

func TestBumpFlipsAndCollects(t *testing.T) {
	w := testWorld(t, formSmall, "  c", "  B", "", "", "  @", floor)
	w.wake()
	hitFromBelow(w, 2, 8)
	if e := w.here().enemies[0]; e.state != stateFlipped || w.ps.points != 100 {
		t.Errorf("enemy state %d, %d points", e.state, w.ps.points)
	}
	w = testWorld(t, formSmall, "  o", "  B", "", "", "  @", floor)
	hitFromBelow(w, 2, 8)
	if w.here().tileAt(2, 7) != tileAir || w.ps.chimes != 1 {
		t.Error("the chime above was not collected")
	}
}

func TestLoaf(t *testing.T) {
	w := testWorld(t, formSmall, below("P")...)
	hitFromBelow(w, 2, 7)
	steps(w, idle, itemEmerge)
	it := &w.here().items[0]
	if it.vx != loafSpeed || it.y != 7*tileSize {
		t.Fatalf("came out with speed %d at %d", it.vx, it.y/unit)
	}
	steps(w, idle, 60)
	it = &w.here().items[0]
	if it.y != 12*tileSize {
		t.Fatalf("did not fall to the floor: %d", it.y/unit)
	}
	it.x = w.p.x
	if count(w.tick(idle), evLoaf) != 1 || w.ps.form != formBig || w.p.h != bigHeight || w.ps.points != itemPoints {
		t.Fatalf("form %d, %d points", w.ps.form, w.ps.points)
	}
	x := w.p.x
	steps(w, right, growFreeze)
	if w.p.x != x {
		t.Error("the world did not stand still while growing")
	}
}

func TestLoafTurnsAtWalls(t *testing.T) {
	w := testWorld(t, formSmall, "  @       X", floor)
	w.spawnItem(itemLoaf, 8, 10)
	steps(w, idle, itemEmerge+40)
	if w.here().items[0].vx != -loafSpeed {
		t.Error("the loaf did not turn")
	}
}

// give puts a thing on the player.
func give(w *world, kind itemKind) {
	it := item{kind: kind}
	it.body = w.p.body
	w.here().items = append(w.here().items, it)
	w.tick(idle)
}

func TestTakingThings(t *testing.T) {
	for _, c := range []struct {
		item        itemKind
		before      form
		after       form
		points      int
		lives, safe int
	}{
		{itemTinder, formSmall, formBig, itemPoints, 3, 0},
		{itemTinder, formBig, formTinder, itemPoints, 3, 0},
		{itemLoaf, formTinder, formTinder, itemPoints, 3, 0},
		{itemHeart, formSmall, formSmall, 0, 4, 0},
		{itemComet, formSmall, formSmall, itemPoints, 3, cometTicks},
	} {
		w := testWorld(t, c.before, flat...)
		give(w, c.item)
		if w.ps.form != c.after || w.ps.points != c.points || w.ps.lives != c.lives || w.p.comet != c.safe {
			t.Errorf("item %d on form %d: %+v, comet %d", c.item, c.before, w.ps, w.p.comet)
		}
	}
}

func TestChimesGiveALife(t *testing.T) {
	w := testWorld(t, formSmall, "  @o", floor)
	w.ps.chimes = chimesForLife - 1
	events := steps(w, right, 20)
	if w.ps.chimes != 0 || w.ps.lives != 4 || count(events, evLife) != 1 || w.ps.points != chimePoints {
		t.Errorf("%+v", w.ps)
	}
}

func TestLimits(t *testing.T) {
	w := testWorld(t, formSmall, flat...)
	w.ps.points, w.ps.lives = maxPoints-10, maxLives
	w.addPoints(100, 0, 0)
	w.addLife(0, 0)
	if w.ps.points != maxPoints || w.ps.lives != maxLives {
		t.Errorf("%+v", w.ps)
	}
}

// onto drops the player onto the first enemy.
func onto(t *testing.T, w *world) []event {
	t.Helper()
	e := &w.here().enemies[0]
	w.p.x, w.p.y = e.x, e.y-e.h-2*unit
	w.p.vx, w.p.vy, w.p.onGround = 0, 4*unit, false
	return w.tick(idle)
}

func enemyWorld(t *testing.T, f form, enemies string) *world {
	t.Helper()
	w := testWorld(t, f, "  @     "+enemies, floor)
	w.wake()
	return w
}

func TestStompAClod(t *testing.T) {
	w := enemyWorld(t, formSmall, "c")
	events := onto(t, w)
	e := w.here().enemies[0]
	if e.state != stateSquashed || count(events, evSquash) != 1 || w.ps.points != 100 || w.p.vy != -stompBounce {
		t.Fatalf("state %d, %d points, vy %d", e.state, w.ps.points, w.p.vy)
	}
	steps(w, idle, squashTicks)
	if len(w.here().enemies) != 0 || w.ps.lives != 3 {
		t.Error("the flat Clod stays or hurts")
	}
}

func TestHeldKeyMakesTheBounceHigher(t *testing.T) {
	height := func(in action) int {
		w := enemyWorld(t, formSmall, "c")
		onto(t, w)
		top := w.p.y
		for range 40 {
			w.tick(in)
			top = min(top, w.p.y)
		}
		return top
	}
	if height(jump) >= height(idle) {
		t.Error("the held key does not help")
	}
}

func TestClodHurts(t *testing.T) {
	w := enemyWorld(t, formBig, "c")
	events := steps(w, right, 60)
	if count(events, evHit) != 1 || w.ps.form != formSmall || w.p.h != smallHeight || w.p.safe == 0 {
		t.Fatalf("form %d, safe %d", w.ps.form, w.p.safe)
	}
	w = enemyWorld(t, formSmall, "c")
	events = steps(w, right, 60)
	if count(events, evLostLife) != 1 || w.ps.lives != 2 {
		t.Fatalf("lives %d", w.ps.lives)
	}
	until(t, w, idle, 300, func() bool { return w.status == statusDead })
}

func TestWalkersTurn(t *testing.T) {
	w := testWorld(t, formSmall, "  @    X cc X", floor)
	w.wake()
	for range 300 {
		w.tick(idle)
		es := w.here().enemies
		if es[0].x < 8*tileSize || es[1].x+es[1].w > 12*tileSize || es[0].x >= es[1].x {
			t.Fatalf("at %d and %d", es[0].x/unit, es[1].x/unit)
		}
	}
}

func TestAmberTurnsAtEdgesAndSlateFalls(t *testing.T) {
	for thing, stays := range map[string]bool{"r": true, "f": false} {
		w := testWorld(t, formSmall, "      "+thing, "     ###", "", "  @", floor)
		w.wake()
		steps(w, idle, 120)
		if got := w.here().enemies[0].y == 9*tileSize; got != stays {
			t.Errorf("%q: stays on its platform is %v", thing, got)
		}
	}
}

func TestShell(t *testing.T) {
	w := enemyWorld(t, formSmall, "f")
	onto(t, w)
	e := &w.here().enemies[0]
	if e.state != stateShell || w.ps.points != 100 {
		t.Fatalf("state %d, %d points", e.state, w.ps.points)
	}
	// A touch from the left kicks it to the right.
	w.p.x, w.p.y, w.p.vy, w.p.onGround = e.x-w.p.w+unit, e.y, 0, true
	e.grace = 0
	events := w.tick(idle)
	e = &w.here().enemies[0]
	if count(events, evKick) != 1 || e.state != stateKicked || e.dir != 1 {
		t.Fatalf("state %d dir %d", e.state, e.dir)
	}
	w.tick(idle)
	if e.vx != shellSpeed || w.ps.lives != 3 {
		t.Fatalf("speed %d", e.vx)
	}
	// A stomp stops it.
	e.grace = 0
	onto(t, w)
	e = &w.here().enemies[0]
	if e.state != stateShell {
		t.Fatalf("not stopped: %d", e.state)
	}
	place(w, 2)
	steps(w, idle, shellCurlTicks-1)
	if w.here().enemies[0].state != stateShell {
		t.Fatal("uncurled too early")
	}
	w.tick(idle)
	if w.here().enemies[0].state != stateWalking {
		t.Fatal("did not uncurl")
	}
}

func TestShellSeriesUpToTheLife(t *testing.T) {
	w := testWorld(t, formSmall, "  @  f cccccccccc", strings.Repeat("#", 60))
	w.wake()
	es := w.here().enemies
	es[0].state, es[0].dir, es[0].n = stateKicked, 1, shellSeries
	// Keep the Clods where they are so that the shell meets them one by one.
	var points []int
	var events []event
	for range 80 {
		for _, e := range w.tick(idle) {
			if e.kind == evPoints {
				points = append(points, int(e.a))
			}
			events = append(events, e)
		}
	}
	want := []int{500, 800, 1000, 2000, 4000, 5000, 8000}
	if !slices.Equal(points, want) || count(events, evLife) != 3 || w.ps.lives != 6 {
		t.Errorf("points %v, %d lives given", points, count(events, evLife))
	}
}

func TestStompSeries(t *testing.T) {
	w := enemyWorld(t, formSmall, "c")
	for i := range len(seriesPoints) + 1 {
		w.here().enemies = []enemy{w.newEnemy(spawn{kind: enemyClod, at: point{10, 10}})}
		w.wake()
		points, lives := w.ps.points, w.ps.lives
		onto(t, w)
		if i < len(seriesPoints) {
			if w.ps.points-points != seriesPoints[i] {
				t.Fatalf("stomp %d gives %d", i+1, w.ps.points-points)
			}
		} else if w.ps.lives != lives+1 {
			t.Fatal("no life after the series")
		}
	}
	until(t, w, idle, 100, func() bool { return w.p.onGround })
	if w.p.series != 0 {
		t.Error("the series goes on after a landing")
	}
}

func TestShellBreaksBricks(t *testing.T) {
	w := testWorld(t, formSmall, "  @    f  B", floor)
	w.wake()
	e := &w.here().enemies[0]
	e.state, e.dir = stateKicked, 1
	events := steps(w, idle, 20)
	if w.here().tileAt(10, 11-1) != tileAir || count(events, evBrickBreak) != 1 || count(events, evShellWall) != 1 {
		t.Error("the shell did not break the brick")
	}
}

func TestSparks(t *testing.T) {
	w := testWorld(t, formTinder, flat...)
	events := steps(w, action{run: true}, 1)
	events = append(events, w.tick(idle)...)
	events = append(events, w.tick(action{run: true})...)
	events = append(events, w.tick(idle)...)
	events = append(events, w.tick(action{run: true})...)
	if w.sparks() != maxSparks || count(events, evSpark) != 2 {
		t.Fatalf("%d sparks", w.sparks())
	}
	// The height of a bounce.
	floorY, top := w.p.y, w.p.y
	bounced := false
	for range 30 {
		for _, e := range w.tick(idle) {
			bounced = bounced || e.kind == evSparkBounce
		}
		if s := w.here().shots; bounced && len(s) > 0 {
			top = min(top, s[0].y)
		}
	}
	if floorY-top != 12*unit {
		t.Errorf("bounces %d units high", (floorY-top)/unit)
	}
}

func TestSparkAgainstEnemies(t *testing.T) {
	for thing, dies := range map[string]bool{"c": true, "f": true, "a": false} {
		w := testWorld(t, formTinder, "  @  "+thing, floor)
		w.wake()
		events := slices.Clone(w.tick(action{run: true}))
		events = append(events, steps(w, idle, 20)...)
		if count(events, evSparkEnd) != 1 || (count(events, evFlip) == 1) != dies {
			t.Errorf("%q: %d flips", thing, count(events, evFlip))
		}
	}
}

func TestSparkEndsAtAWall(t *testing.T) {
	w := testWorld(t, formTinder, "  @   X", floor)
	w.tick(action{run: true})
	steps(w, idle, 30)
	if w.sparks() != 0 {
		t.Error("the spark goes on")
	}
}

func TestComet(t *testing.T) {
	w := enemyWorld(t, formSmall, "c f a")
	w.p.comet = cometTicks
	events := steps(w, right, 120)
	if count(events, evFlip) != 3 || w.ps.lives != 3 {
		t.Errorf("%d enemies flipped", count(events, evFlip))
	}
	events = steps(w, idle, cometTicks-120)
	if w.p.comet != 0 || count(events, evCometEnd) != 1 {
		t.Error("the comet does not end")
	}
}

func TestPitAndTimer(t *testing.T) {
	w := testWorld(t, formBig, "  @", "###")
	until(t, w, right, 200, func() bool { return w.status == statusDead })
	if w.ps.lives != 2 || w.ps.form != formSmall {
		t.Errorf("%+v", w.ps)
	}
	w = testWorld(t, formSmall, flat...)
	w.time = hurryTime + 1
	if count(steps(w, idle, timerTicks), evHurry) != 1 {
		t.Error("no warning")
	}
	w.time = 1
	w.p.comet = cometTicks
	if count(steps(w, idle, timerTicks), evLostLife) != 1 {
		t.Error("the timer did not take a life")
	}
}

func TestHalfway(t *testing.T) {
	w := testWorld(t, formSmall, "  @  :", floor)
	events := steps(w, right, 60)
	if !w.ps.halfway || count(events, evHalfway) != 1 {
		t.Fatal("halfway point not taken")
	}
	again := newWorld(w.lv, 1, w.ps, 1)
	if again.p.x/tileSize != 5 {
		t.Errorf("starts in column %d", again.p.x/tileSize)
	}
}

func TestSecondQuest(t *testing.T) {
	lv := testLevel(t, "lift: 10 5 3 vertical 2", "  @ c  *", floor)
	first := newWorld(lv, 1, newPlayerState(), 1).here()
	second := newWorld(lv, 1, newPlayerState(), 2).here()
	if len(first.enemies) != 1 || len(second.enemies) != 2 || second.enemies[0].kind != enemyBeetle {
		t.Errorf("enemies %d and %d", len(first.enemies), len(second.enemies))
	}
	if second.lifts[0].w != first.lifts[0].w*2/3 {
		t.Error("lifts are not shorter")
	}
}

func TestRopeGrades(t *testing.T) {
	for height, points := range map[int]int{0: 100, 17: 100, 18: 400, 57: 400, 58: 800, 81: 800, 82: 2000, 109: 2000, 110: 5000, 150: 5000} {
		if _, got := ropeGrade(height); got != points {
			t.Errorf("height %d gives %d, want %d", height, got, points)
		}
	}
}

func ropeWorld(t *testing.T) *world {
	return testWorld(t, formSmall, "       |", "       |", "       |", "       |", "  @    |", floor)
}

func TestRope(t *testing.T) {
	for time, bells := range map[int]int{400: 0, 301: 1, 303: 3, 306: 6, 309: 0} {
		w := ropeWorld(t)
		place(w, 7) // The rope is taken in the first tick.
		w.time = time
		var events []event
		for range 2000 {
			events = append(events, w.tick(right)...)
		}
		want := 100 + time*timePoints + bells*extraBellPoint
		if w.status != statusWon || w.ps.points != want || count(events, evExtraBell) != bells || count(events, evRopeBell) != 1 {
			t.Errorf("time %d: status %d, %d points, want %d", time, w.status, w.ps.points, want)
		}
	}
}

func TestRopeHeight(t *testing.T) {
	w := ropeWorld(t)
	place(w, 6)
	events := steps(w, action{dir: 1, jump: true}, 60)
	i := slices.IndexFunc(events, func(e event) bool { return e.kind == evRope })
	if i < 0 || events[i].b < 10 {
		t.Fatalf("events %v", events)
	}
}

func TestLostLifeBeatsTheEnd(t *testing.T) {
	w := ropeWorld(t)
	place(w, 6)
	w.time, w.clock = 1, timerTicks-1
	w.here().enemies = []enemy{w.newEnemy(spawn{kind: enemyClod, at: point{7, 10}})}
	w.p.x = 7*tileSize - w.p.w + 2*unit
	w.tick(right)
	if w.status != statusDying {
		t.Errorf("status %d", w.status)
	}
}

func TestCloneIsIndependent(t *testing.T) {
	lv, err := loadLevel("1-1")
	if err != nil {
		t.Fatal(err)
	}
	a := newWorld(lv, 7, newPlayerState(), 1)
	steps(a, run, 100)
	b := a.clone()
	steps(b, action{dir: 1, run: true, jump: true}, 60)
	b.here().setTile(0, 0, tileStone)
	c := a.clone()
	steps(a, run, 60)
	steps(c, run, 60)
	if a.p != c.p || a.scroll != c.scroll || !slices.Equal(a.here().enemies, c.here().enemies) {
		t.Error("a clone changed its original")
	}
	if a.here().tileAt(0, 0) != tileAir || lv.areas[0].tiles[0] != tileAir {
		t.Error("tiles are shared after a change")
	}
}

// The timer runs out in the tick in which the rope is taken: the life is lost.
func TestTimeRunsOutOnTheRope(t *testing.T) {
	w := ropeWorld(t)
	place(w, 6)
	w.time, w.clock = 1, timerTicks-1
	w.p.x = 7*tileSize - w.p.w + 7*unit
	events := w.tick(right)
	if w.status != statusDying || count(events, evRope) != 0 {
		t.Errorf("status %d", w.status)
	}
}
