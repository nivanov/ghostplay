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
	"reflect"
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

// newTestWorld returns a world with a small map. The last row is row 14, the first column is column 1,
// and everything around it is solid. PP is where the player starts, and
// GG is the first guard. Other guards are locked in at the top. If the map has no yams, there is one
// that can't be reached, so that the door stays closed.
func newTestWorld(t *testing.T, rows ...string) *world {
	t.Helper()
	l := &level{doorX: -1}
	for x := range mapW {
		for y := range mapH {
			l.cells[x][y] = cellSolid
		}
	}
	px, py := playerStartX, playerStartY
	gx, gy := guardStartX[0], 0
	for i, row := range rows {
		y := mapH - 1 - len(rows) + i
		for j, ch := range row {
			x := j + 1
			if ch == 'P' {
				if j == 0 || row[j-1] != 'P' {
					px, py = x, y
				}
				ch = ' '
			}
			if ch == 'G' {
				if j == 0 || row[j-1] != 'G' {
					gx, gy = x, y
				}
				ch = ' '
			}
			c, ok := mapCells[ch]
			if !ok {
				t.Fatalf("unknown character %q", ch)
			}
			l.cells[x][y] = c
			switch c {
			case cellYam:
				l.yams++
			case cellDoorL:
				l.doorX = x
			}
		}
	}
	if l.yams == 0 {
		l.yams = 1
	}
	w := newWorld(l, rand.New(rand.NewPCG(1, 2)))
	w.player.actor = newActor(px, py)
	w.guards[0].actor = newActor(gx, gy)
	return w
}

// row returns the cells of a row from column 1 on, as in newTestWorld. Holes are o.
func row(w *world, y, width int) string {
	var sb strings.Builder
	for x := 1; x <= width; x++ {
		c := w.cells[x][y]
		if c == cellHole {
			sb.WriteByte('o')
			continue
		}
		for ch, mc := range mapCells {
			if mc == c && ch != '?' {
				sb.WriteRune(ch)
			}
		}
	}
	return sb.String()
}

// play does one tick with in and then ticks without keys. It returns the kinds of all events.
func play(w *world, in action, ticks int) []eventKind {
	var kinds []eventKind
	for range ticks {
		for _, e := range w.tick(in) {
			kinds = append(kinds, e.kind)
		}
		in = actNone
	}
	return kinds
}

// wantAt checks the position of the player's left cell. The player must be aligned.
func wantAt(t *testing.T, w *world, x, y int) {
	t.Helper()
	p := &w.player
	if p.x() != x || p.y() != y || !p.isAligned() {
		t.Fatalf("tick %d: the player is at (%d, %d) + %d, want (%d, %d)", w.ticks, p.px, p.py, p.sub, x*cellW, y*cellH)
	}
}

func TestMoveSideways(t *testing.T) {
	w := newTestWorld(t, "PP  %")
	for i, in := range []action{actRight, actNone, actNone, actNone} {
		w.tick(in)
		if w.player.px != 3+i {
			t.Fatalf("tick %d: px = %d, want %d", i+1, w.player.px, 3+i)
		}
	}
	if w.player.pose() != poseRun {
		t.Errorf("pose = %v, want run", w.player.pose())
	}
	play(w, actNone, 3) // The brick stops the player.
	wantAt(t, w, 3, 14)
	if w.player.pose() != poseStand || w.player.last != dirRight {
		t.Errorf("pose = %v, last = %v", w.player.pose(), w.player.last)
	}
	play(w, actLeft, 1)
	if w.player.px != 5 {
		t.Errorf("px = %d, want 5", w.player.px)
	}
	play(w, actRight, 1) // Turn back between two cells.
	wantAt(t, w, 3, 14)
}

func TestStop(t *testing.T) {
	w := newTestWorld(t, "PP      ")
	play(w, actRight, 3)
	play(w, actStop, 5) // It still gets to the next cell.
	wantAt(t, w, 3, 14)
}

// TestCells checks each row of the cell table in the spec. The player walks, climbs and falls through
// the two cells, and stands on them.
func TestCells(t *testing.T) {
	for _, tt := range []struct {
		cells                              string
		walk, climb, fallThrough, standsOn bool
	}{
		{"  ", true, true, true, false},
		{"##", false, false, false, true},
		{"%%", false, false, false, true},
		{"^^", true, true, true, true},
		{"[]", true, true, false, true},
		{"$$", true, true, true, false},
		{"12", true, true, true, false},
		{"34", true, true, true, false},
		{"<>", true, false, true, false}, // The door is only in row 0, above a ladder.
	} {
		t.Run(tt.cells, func(t *testing.T) {
			w := newTestWorld(t, "PP"+tt.cells)
			if got := w.canGoRight(1, 14); got != tt.walk {
				t.Errorf("walk = %t", got)
			}
			w = newTestWorld(t, tt.cells, "[]")
			if got := w.canGoUp(1, 14); got != tt.climb {
				t.Errorf("climb = %t", got)
			}
			w = newTestWorld(t, "PP", tt.cells, "  ")
			if got := w.canFall(1, 12, true); got != tt.fallThrough {
				t.Errorf("falls through = %t", got)
			}
			if got := !w.canFall(1, 12, false); got != tt.standsOn {
				t.Errorf("stands on = %t", got)
			}
		})
	}
}

func TestFall(t *testing.T) {
	w := newTestWorld(t,
		"PP  ",
		"^^  ",
		"  ^^",
		"    ",
	)
	got := play(w, actRight, 4)
	if len(got) != 0 {
		t.Errorf("events = %v, want none", got)
	}
	wantAt(t, w, 3, 11)
	play(w, actNone, 1)
	if w.player.pose() != poseFall {
		t.Errorf("pose = %v, want fall", w.player.pose())
	}
	play(w, actLeft, 3) // Keys are ignored.
	wantAt(t, w, 3, 12)
	play(w, actNone, 8) // The floor doesn't stop the fall.
	wantAt(t, w, 3, 14)
	if got := play(w, actNone, 10); !slices.Equal(got, []eventKind{evLand}) {
		t.Errorf("events = %v, want a landing", got)
	}
	wantAt(t, w, 3, 14) // The player stops after a fall.
}

func TestFallNeedsBothCells(t *testing.T) {
	w := newTestWorld(t,
		"PP     ",
		"^^ ^  ^",
		"       ",
	)
	play(w, actRight, 8)
	wantAt(t, w, 5, 12) // Over a gap of 1 cell.
	play(w, actNone, 10)
	wantAt(t, w, 5, 14)
}

func TestFallStopsAtLadder(t *testing.T) {
	w := newTestWorld(t,
		"PP  ",
		"^^  ",
		"    ",
		"  []",
	)
	play(w, actRight, 30)
	wantAt(t, w, 3, 13)
}

func TestFallStopsInLava(t *testing.T) {
	w := newTestWorld(t,
		"PP",
		"12",
		"12",
	)
	if !w.canFall(1, 12, true) || w.canFall(1, 13, true) {
		t.Error("the fall should stop in the first lava")
	}
}

func TestLadder(t *testing.T) {
	w := newTestWorld(t,
		"        ",
		"  []^^^ ",
		"PP[]    ",
	)
	play(w, actUp, 4) // The player is 1 cell too far to the left.
	wantAt(t, w, 1, 14)
	play(w, actRight, 2)
	wantAt(t, w, 2, 14)
	play(w, actUp, 2)
	wantAt(t, w, 3, 14)
	play(w, actNone, 1)
	if w.player.py != 28 || w.player.pose() != poseClimb {
		t.Errorf("py = %d, pose = %v", w.player.py, w.player.pose())
	}
	play(w, actNone, 1)
	if w.player.py != 27 {
		t.Errorf("py = %d, want 27", w.player.py)
	}
	play(w, actNone, 2)
	wantAt(t, w, 3, 13)
	play(w, actNone, 10)
	wantAt(t, w, 3, 12) // On top of the ladder.
	play(w, actRight, 2)
	wantAt(t, w, 4, 12)
	play(w, actStop, 1)
	play(w, actDown, 2) // Now it is 1 cell too far to the right.
	wantAt(t, w, 3, 12)
	play(w, actNone, 20)
	wantAt(t, w, 3, 14)
}

func TestRunStopsAtLadder(t *testing.T) {
	bottom := []string{"          ", "    []    ", "    []    "}
	top := []string{"          ", "^^^^[]^^^^", "    []    "}
	for _, tt := range []struct {
		name  string
		rows  []string
		x, y  int // At the start.
		in    action
		pastX int // Where the same key leads after the stop.
	}{
		{"to the right", bottom, 1, 14, actRight, 9},
		{"to the left", bottom, 9, 14, actLeft, 1},
		{"to the right on top", top, 1, 12, actRight, 9},
		{"to the left on top", top, 9, 12, actLeft, 1},
	} {
		t.Run(tt.name, func(t *testing.T) {
			w := newTestWorld(t, tt.rows...)
			w.player.actor = newActor(tt.x, tt.y)
			play(w, tt.in, 30)
			wantAt(t, w, 5, tt.y)
			if w.player.pose() != poseStand {
				t.Errorf("pose = %v, want stand", w.player.pose())
			}
			play(w, tt.in, 30)
			wantAt(t, w, tt.pastX, tt.y)
		})
	}
}

func TestLadderEnds(t *testing.T) {
	w := newTestWorld(t,
		"%   ",
		"[]  ",
		"    ",
		"    ",
	)
	w.player.actor = newActor(1, 12)
	play(w, actUp, 5) // Half a brick above is enough.
	wantAt(t, w, 1, 12)
	play(w, actRight, 20)
	wantAt(t, w, 3, 14)
}

func TestDropFromLadder(t *testing.T) {
	for _, tt := range []struct {
		name string
		rows []string
		x, y int // At the start.
		want int // Row at the end.
	}{
		{"both halves", []string{"[]  ", "    ", "    "}, 1, 12, 14},
		{"one half", []string{" [] ", "$   ", "    "}, 1, 12, 14},
		{"climbs down first", []string{"[]  ", "[]  ", "    ", "    "}, 1, 11, 14},
		{"through a floor", []string{"[]  ", "    ", "    ", "^^^^", "    "}, 1, 10, 14},
		{"onto a floor", []string{"[]  ", "    ", "^^^^"}, 1, 12, 13},
		{"brick below", []string{"[]  ", "%   ", "    "}, 1, 12, 12},
		{"floor below", []string{"[]  ", " ^  ", "    "}, 1, 12, 12},
	} {
		t.Run(tt.name, func(t *testing.T) {
			w := newTestWorld(t, tt.rows...)
			w.player.actor = newActor(tt.x, tt.y)
			play(w, actNone, 10)
			wantAt(t, w, tt.x, tt.y) // The ladder holds the player without a key.
			play(w, actDown, 40)
			wantAt(t, w, tt.x, tt.want)
		})
	}
}

func TestHalfLadder(t *testing.T) {
	w := newTestWorld(t,
		"PP    ",
		"   [  ",
		"      ",
	)
	w.player.actor = newActor(4, 12)
	play(w, actDown, 10)
	wantAt(t, w, 4, 12)
	w.player.actor = newActor(4, 13)
	play(w, actUp, 10)
	wantAt(t, w, 4, 13)
}

func TestClimbTurnsBack(t *testing.T) {
	w := newTestWorld(t, "[]", "[]", "[]")
	for ticks := 1; ticks < 4; ticks++ {
		w.player.actor = newActor(1, 13)
		play(w, actStop, 1)
		play(w, actUp, ticks)
		play(w, actDown, ticks)
		wantAt(t, w, 1, 13)
	}
}

func TestBlockedDirectionStops(t *testing.T) {
	w := newTestWorld(t, "PP        ")
	for _, in := range []action{actUp, actDown} {
		x := w.player.x()
		play(w, actRight, 3) // Between two cells.
		play(w, in, 10)
		wantAt(t, w, x+2, 14)
		if w.player.pose() != poseStand {
			t.Errorf("pose = %v after %v, want stand", w.player.pose(), in)
		}
	}

	w = newTestWorld(t, "[]%", "[]%", "[]%", "[]%")
	play(w, actUp, 5) // On a ladder beside a wall.
	play(w, actRight, 10)
	wantAt(t, w, 1, 12)
}

// A turn that is possible in the next cell doesn't stop the player.
func TestTurnBetweenCells(t *testing.T) {
	w := newTestWorld(t,
		"        ",
		"^^^^[]^^",
		"PP  []  ",
	)
	play(w, actRight, 5)
	play(w, actUp, 1) // The player runs on to column 4, and from there to the ladder.
	wantAt(t, w, 4, 14)
	play(w, actNone, 2)
	wantAt(t, w, 5, 14)
	play(w, actNone, 8)
	wantAt(t, w, 5, 12)
}

func TestBlockedDirectionIsKept(t *testing.T) {
	w := newTestWorld(t, "PP  %")
	play(w, actUp, 10)
	wantAt(t, w, 1, 14)
	w.cells[1][14], w.cells[2][14], w.cells[1][13], w.cells[2][13] = cellLadderL, cellLadderR, cellEmpty, cellEmpty
	play(w, actNone, 4)
	wantAt(t, w, 1, 13)
}

func TestYamsDoorAndLevelComplete(t *testing.T) {
	rows := make([]string, 15) // Up to row 0.
	for y := range rows {
		rows[y] = "[]    "
	}
	rows[0] = "<>####"
	rows[14] = "[]  $$"
	w := newTestWorld(t, rows...)
	play(w, actUp, 60)
	wantAt(t, w, 1, 1) // The door is closed.
	play(w, actDown, 60)
	wantAt(t, w, 1, 14)

	r := newRound(3)
	var kinds []eventKind
	play := func(in action, ticks int) {
		for range ticks {
			events := w.tick(in)
			r.add(events)
			for _, e := range events {
				kinds = append(kinds, e.kind)
			}
			in = actNone
		}
	}
	play(actRight, 10)
	wantAt(t, w, 5, 14)
	if want := []eventKind{evYam, evYam, evDoorOpen}; !slices.Equal(kinds, want) || !w.doorOpen {
		t.Errorf("events = %v, want %v", kinds, want)
	}
	if r.score != 500 {
		t.Errorf("score = %d, want 500", r.score)
	}
	play(actLeft, 8)
	play(actUp, 55)
	if w.state != statePlaying {
		t.Error("the player isn't in the door yet")
	}
	play(actNone, 1)
	if w.state != stateWon || kinds[len(kinds)-1] != evLevelDone {
		t.Errorf("state = %v, events = %v", w.state, kinds)
	}
	if r != (round{level: 4, lives: 6, score: 2000, levelScore: 2000}) {
		t.Errorf("round = %+v", r)
	}
	if ticks := w.ticks; w.tick(actDown) != nil || w.ticks != ticks {
		t.Error("nothing should happen after the end")
	}
}

func TestDoorOpensAt75Percent(t *testing.T) {
	for yams, want := range map[int]int{1: 1, 3: 3, 4: 3, 5: 4, 6: 5, 8: 6, 22: 17, 100: 75} {
		w := &world{yams: yams, yamsLeft: yams - want + 1}
		if w.checkDoor(); w.doorOpen {
			t.Errorf("%d yams: the door is open after %d", yams, want-1)
		}
		w.yamsLeft--
		if w.checkDoor(); !w.doorOpen {
			t.Errorf("%d yams: the door is closed after %d", yams, want)
		}
	}
}

func TestRestartKeepsYams(t *testing.T) {
	levels, err := embeddedLevels()
	if err != nil {
		t.Fatal(err)
	}
	l := levels[numWarmups]
	rng := rand.New(rand.NewPCG(1, 2))
	w := newWorld(l, rng)
	var homes []place
	for x := range w.cells {
		for y, c := range w.cells[x] {
			if c == cellYam {
				homes = append(homes, place{uint8(x), uint8(y)})
			}
		}
	}
	at := func(w *world, i int) cell { return w.cells[homes[i].x][homes[i].y] }

	// The player takes yam 0. A guard drops yam 1 somewhere else, and another guard has yam 2.
	w.player.actor = newActor(int(homes[0].x), int(homes[0].y))
	w.takeYams()
	g := &w.guards[0]
	g.actor = newActor(int(homes[1].x), int(homes[1].y))
	w.takeGuardYam(g)
	x, y := playerStartX+20, playerStartY
	w.cells[x][y], w.cells[x][y+1] = cellEmpty, cellSolid
	g.actor = newActor(x, y)
	g.yamSteps = 0
	w.carryYam(g)
	g = &w.guards[1]
	g.actor = newActor(int(homes[2].x), int(homes[2].y))
	w.takeGuardYam(g)
	if w.cells[x][y] != cellYam || !g.hasYam || w.yamsLeft != l.yams-1 {
		t.Fatalf("cell = %d, guard = %+v, yamsLeft = %d", w.cells[x][y], g, w.yamsLeft)
	}

	next := w.restart(l, rng)
	want := l.cells
	want[homes[0].x][homes[0].y] = cellEmpty
	if next.cells != want || next.yamsLeft != l.yams-1 || next.yams != l.yams {
		t.Errorf("yams 0 to 2 = %d %d %d, yamsLeft = %d", at(next, 0), at(next, 1), at(next, 2), next.yamsLeft)
	}

	// A yam is lost with its guard.
	w.killGuard(g)
	if next = w.restart(l, rng); at(next, 2) != cellEmpty || next.yamsLeft != l.yams-2 {
		t.Errorf("yam 2 = %d, yamsLeft = %d", at(next, 2), next.yamsLeft)
	}
}

func TestRoundLives(t *testing.T) {
	r := newRound(0)
	for i := 1; i <= startLives; i++ {
		if got := r.loseLife(); got != (i < startLives) {
			t.Errorf("life %d: %t", i, got)
		}
	}
	r.lives = maxLives
	r.add([]event{{kind: evLevelDone}})
	if r.lives != maxLives {
		t.Errorf("lives = %d", r.lives)
	}
}

// TestClone plays the same random actions in a world and in its clone.
func TestRoundSkipLevel(t *testing.T) {
	for _, tt := range []struct{ levelScore, score, want int }{
		{0, 0, 0},
		{0, 5000, 0},
		{1000, 3000, 0},
		{4000, 4000, 4000 - skipCost},
		{4000, 6000, 4000 - skipCost},
	} {
		r := round{level: 2, lives: 3, score: tt.score, levelScore: tt.levelScore}
		r.skipLevel()
		if want := (round{level: 3, lives: 3, score: tt.want, levelScore: tt.want}); r != want {
			t.Errorf("%+v: round = %+v, want %+v", tt, r, want)
		}
	}
}

func TestClone(t *testing.T) {
	levels, err := embeddedLevels()
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range levels {
		a := newWorld(l, rand.New(rand.NewPCG(1, 2)))
		rng := rand.New(rand.NewPCG(3, 4))
		play := func(worlds ...*world) {
			for range 1000 {
				in := actNone
				if rng.IntN(5) == 0 {
					in = action(rng.IntN(int(numActions)))
				}
				var first []event
				for i, w := range worlds {
					if events := w.tick(in); i == 0 {
						first = events
					} else if !slices.Equal(events, first) {
						t.Fatalf("%s: events = %v, want %v", l.name, events, first)
					}
				}
			}
		}
		play(a)
		b := a.clone()
		play(a, b)
		a.events, b.events, a.eventBuf, b.eventBuf = nil, nil, [16]event{}, [16]event{}
		if !reflect.DeepEqual(a, b) {
			t.Errorf("%s: the clone is different", l.name)
		}
	}
}

func BenchmarkTick(b *testing.B) {
	levels, err := embeddedLevels()
	if err != nil {
		b.Fatal(err)
	}
	start := newWorld(levels[numWarmups], rand.New(rand.NewPCG(1, 2)))
	w := start.clone()
	b.ReportAllocs()
	for i := range b.N {
		if w.tick(action(i >> 4 % int(actStop))); w.state != statePlaying {
			*w = *start
		}
	}
}
