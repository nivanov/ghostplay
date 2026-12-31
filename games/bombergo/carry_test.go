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

import "testing"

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

// carryKick runs right until the bomb was kicked.
func carryKick(t *testing.T, w *world) {
	t.Helper()
	wantEvent(t, ticks(w, 2, move{dir: dirRight}), evKick)
}

func TestKickStopsBeforeWhatIsNotPlainFloor(t *testing.T) {
	for _, c := range []struct {
		name, row string
		setup     func(*world)
	}{
		{name: "brick", row: "#@o...b"},
		{name: "solid", row: "#@o...#"},
		{name: "bomb", row: "#@o...o"},
		{name: "exit brick", row: "#@o...E"},
		{name: "power brick", row: "#@o...P"},
		{name: "open exit", row: "#@o...e"},
		{name: "free power-up", row: "#@o...p"},
		{name: "enemy", row: "#@o...1", setup: func(w *world) { w.enemies[0].wait = 1000 }},
		{name: "hole", row: "#@o....", setup: func(w *world) { exGround(w, groundHole, [2]int{6, 1}) }},
	} {
		t.Run(c.name, func(t *testing.T) {
			w := exWorld(t, 6, "", c.row)
			if c.setup != nil {
				c.setup(w)
			}
			carryKick(t, w)
			ev := wantEvent(t, ticks(w, 60, move{}), evBombStops)
			b := &w.bombs[0]
			if ev.cell != w.cell(5, 1) || b.place != placeAt(5, 1) || b.slide != dirNone {
				t.Errorf("bomb stops at %+v, event at %d", b.place, ev.cell)
			}
		})
	}
}

func TestKickSpeedAndFuse(t *testing.T) {
	for _, c := range []struct {
		name  string
		isIce bool
		want  int
	}{{"floor", false, 2}, {"ice", true, 3}} {
		t.Run(c.name, func(t *testing.T) {
			w := exWorld(t, 6, "", "#@o")
			if c.isIce {
				for x := 2; x < 29; x++ {
					exGround(w, groundIce, [2]int{x, 1})
				}
			}
			carryKick(t, w)
			before, _ := exUnits(w.bombs[0].place)
			ticks(w, 10, move{})
			after, _ := exUnits(w.bombs[0].place)
			if got := after - before; got != 10*c.want {
				t.Errorf("%d units in 10 ticks, want %d", got, 10*c.want)
			}
		})
	}
}

func TestKickFuseGoesOn(t *testing.T) {
	w := exWorld(t, 6, "", "#@o...b")
	start := w.n
	carryKick(t, w)
	n := ticksUntil(t, w, evExplosion, 300)
	if got := n - start + 1; got != fuseTicks {
		t.Errorf("explodes after %d ticks, want %d", got, fuseTicks)
	}
}

func TestKickImpossible(t *testing.T) {
	for _, c := range []struct {
		name                    string
		r                       *rules
		kick, bombPass, walksIn bool
		row                     string
	}{
		{name: "no power", r: normalRules, row: "#@o."},
		{name: "classic", r: classicRules, kick: true, row: "#@o."},
		{name: "way blocked", r: normalRules, kick: true, row: "#@ob"},
		{name: "blocked with bomb pass", r: normalRules, kick: true, bombPass: true, walksIn: true, row: "#@ob"},
	} {
		t.Run(c.name, func(t *testing.T) {
			w := testWorld(t, c.r, 6, "", c.row)
			w.powers.Kick, w.powers.BombPass = c.kick, c.bombPass
			ev := ticks(w, 40, move{dir: dirRight})
			if len(eventsOf(ev, evKick)) > 0 || w.bombs[0].place != placeAt(2, 1) {
				t.Errorf("bomb was kicked to %+v", w.bombs[0].place)
			}
			if walked := w.player.place != placeAt(1, 1); walked != c.walksIn {
				t.Errorf("player at %+v", w.player.place)
			}
		})
	}
}

func TestKickedBombExplodesWhereAFlameHitsIt(t *testing.T) {
	w := exWorld(t, 6, "", "#@o")
	carryKick(t, w)
	for w.bombs[0].x != 5 {
		w.tick(move{})
	}
	w.addBomb(w.cell(5, 2), 1, false)
	var cells []int
	for _, e := range eventsOf(ticks(w, 12, move{}), evExplosion) {
		cells = append(cells, e.cell)
	}
	if len(cells) != 2 || cells[1] != w.cell(5, 1) {
		t.Errorf("explosions at %v, want the second at %d", cells, w.cell(5, 1))
	}
}

func TestThrowFlight(t *testing.T) {
	for _, c := range []struct {
		name         string
		rows         []string
		dir          direction
		x, y         int // Where it lies at the end.
		bounces      int
		noThrowPower bool
	}{
		{name: "own tile", rows: []string{"", "#@"}, dir: dirRight, x: 4, y: 1},
		{name: "next tile", rows: []string{"", "#@o"}, dir: dirRight, x: 5, y: 1},
		{name: "over bricks and bombs", rows: []string{"", "#@bbb"}, dir: dirRight, x: 5, y: 1, bounces: 1},
		{name: "bounce over a row", rows: []string{"", "#@..bbb"}, dir: dirRight, x: 7, y: 1, bounces: 3},
		{name: "down over a brick", rows: []string{"", "#@", "#b", "#b"}, dir: dirDown, x: 1, y: 4},
	} {
		t.Run(c.name, func(t *testing.T) {
			w := exWorld(t, 12, c.rows...)
			if w.bombGrid[w.cell(2, 1)] == 0 {
				w.addBomb(w.cell(1, 1), fuseTicks, false)
			}
			w.player.dir = c.dir
			w.tick(move{throw: true})
			start, fuse := w.n-1, w.bombs[0].fuse
			if w.bombs[0].state != bombFlies {
				t.Fatalf("bomb doesn't fly: %+v", w.bombs[0])
			}
			total := throwTicks + c.bounces*bounceTicks
			for w.n < start+total {
				if w.bombs[0].state != bombFlies {
					t.Fatalf("lands after %d ticks, want %d", w.n-start, total)
				}
				if w.bombs[0].fuse != fuse {
					t.Fatalf("fuse burns in the air")
				}
				w.tick(move{})
			}
			if b := w.bombs[0]; b.state != bombLies || b.place != placeAt(c.x, c.y) {
				t.Errorf("state %d at %+v, want to lie at %d, %d", b.state, b.place, c.x, c.y)
			}
		})
	}
}

func TestThrowImpossible(t *testing.T) {
	for _, c := range []struct {
		name string
		row  string
		dir  direction
	}{
		{"border is too close", "#@", dirLeft},
		{"nothing free before the border", "#@..bbbbbbbbbbbbbbbbbbbbbbbbbb#", dirRight},
	} {
		t.Run(c.name, func(t *testing.T) {
			w := exWorld(t, 12, "", c.row)
			w.addBomb(w.cell(1, 1), fuseTicks, false)
			w.player.dir = c.dir
			wantEvent(t, w.tick(move{throw: true}), evNoThrow)
			if b := w.bombs[0]; b.state != bombLies || b.place != placeAt(1, 1) {
				t.Errorf("bomb %+v", b)
			}
		})
	}
}

func TestThrowNeedsPowerAndNormalMode(t *testing.T) {
	for _, r := range []*rules{normalRules, classicRules} {
		w := testWorld(t, r, 12, "", "#@")
		w.powers.Throw = r.isClassic
		w.addBomb(w.cell(1, 1), fuseTicks, false)
		if ev := w.tick(move{throw: true}); len(eventsOf(ev, evThrow))+len(eventsOf(ev, evNoThrow)) > 0 {
			t.Errorf("%s: %v", r.name, ev)
		}
	}
}

func TestThrownBombIsOutOfReachOfFlames(t *testing.T) {
	w := exWorld(t, 12, "", "#@")
	w.addBomb(w.cell(1, 1), fuseTicks, false)
	w.tick(move{throw: true})
	for x := 1; x <= 4; x++ {
		w.flames[w.cell(x, 1)] = 2
	}
	ticks(w, 8, move{})
	if w.bombs[0].state != bombFlies {
		t.Errorf("a flame reaches the bomb in the air: %+v", w.bombs[0])
	}
}

func TestThrownBombStunsFor120Ticks(t *testing.T) {
	w := exWorld(t, 12, "", "#@")
	w.addBomb(w.cell(1, 1), 600, false)
	w.tick(move{throw: true})
	ticks(w, throwTicks-2, move{})
	putEnemy(w, typeGrin, 4, 1)
	n := ticksUntil(t, w, evStun, throwTicks)
	e := &w.enemies[0]
	at := e.place
	for w.n < n+stunTicks {
		if w.tick(move{}); e.place != at {
			t.Fatalf("moves %d ticks after the hit", w.n-1-n)
		}
	}
	if e.stun != 0 {
		t.Errorf("still stunned for %d ticks after %d", e.stun, stunTicks)
	}
	if ticks(w, 100, move{}); e.place == at {
		t.Error("never moves again")
	}
}

// A flame that already burns where a bomb arrives. Fire and boss attacks explode such a bomb.
func TestBombArrivingInAFlameExplodes(t *testing.T) {
	for _, c := range []struct {
		name string
		move move
	}{{"kicked", move{dir: dirRight}}, {"thrown", move{throw: true}}} {
		t.Run(c.name, func(t *testing.T) {
			w := exWorld(t, 12, "", "#@o")
			x := 5
			w.player.dir = dirRight
			if c.move.throw {
				w.tick(c.move)
				ticks(w, throwTicks-4, move{})
			} else {
				w.tiles[w.cell(6, 1)] = tileBrick
				carryKick(t, w)
			}
			w.flames[w.cell(x, 1)] = flameSteps
			if len(eventsOf(ticks(w, 40, move{}), evExplosion)) == 0 {
				t.Errorf("the bomb passes or lies in a burning flame without exploding: %+v", w.bombs[0])
			}
		})
	}
}

// The spec lets a player with Kick push every bomb that has a free tile behind it, also one that a belt moves.
func TestKickBombThatRidesABelt(t *testing.T) {
	w := exWorld(t, 12, "", "", "", "")
	for x := 3; x <= 9; x++ {
		exGround(w, groundBeltLeft, [2]int{x, 3})
	}
	w.player.place = placeAt(5, 4)
	w.addBomb(w.cell(7, 3), 600, false)
	for w.cellOf(w.bombs[0].place) != w.cell(5, 3) {
		w.tick(move{})
	}
	if len(eventsOf(ticks(w, 20, move{dir: dirUp}), evKick)) == 0 {
		t.Error("a bomb that moves on a belt can't be kicked")
	}
}
