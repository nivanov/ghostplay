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

// roundWin plays a world to its end with as little as possible.
func roundWin(t *testing.T, w *world) {
	t.Helper()
	switch w.kind {
	case kindStage:
		w.enemies = [maxEnemies]enemy{}
		w.tiles[w.cellOf(w.player.place)] = tileExit
	case kindBonus:
		w.timeLeft = 1
	case kindBoss:
		w.extras.boss.health = 1
		w.flames[w.cellOf(w.extras.boss.place)] = flameSteps
	}
	for range 1000 {
		if w.tick(move{}); w.state != statePlaying {
			break
		}
	}
	if w.state != stateWon {
		t.Fatalf("world of kind %d in stage %d isn't won", w.kind, w.stage)
	}
}

func TestRoundOrder(t *testing.T) {
	for _, r := range []*rules{classicRules, normalRules} {
		var want []string
		for s := 1; s <= 50; s++ {
			want = append(want, fmt.Sprintf("stage %d", s))
			if s%10 == 0 && !r.isClassic {
				want = append(want, fmt.Sprintf("boss %d", s))
			}
			if s%5 == 0 && s < 50 {
				want = append(want, fmt.Sprintf("bonus %d", s))
			}
		}
		rd := newRound(r, 1, startPowers())
		var got []string
		lives := rd.lives
		for seed := uint64(1); rd.leg != legEnding && seed < 100; seed++ {
			w := rd.newWorld(seed)
			name := [...]string{kindStage: "stage", kindBonus: "bonus", kindBoss: "boss"}[w.kind]
			got = append(got, fmt.Sprintf("%s %d", name, w.stage))
			roundWin(t, w)
			if w.kind != kindBonus {
				lives = min(lives+1, 99)
			}
			rd.win(w)
			if rd.lives != lives {
				t.Fatalf("%s: %d lives after %v, want %d", r.name, rd.lives, got[len(got)-1], lives)
			}
		}
		if !slices.Equal(got, want) {
			t.Errorf("%s:\n got %v\nwant %v", r.name, got, want)
		}
	}
}

func TestRoundLives(t *testing.T) {
	for r, want := range map[*rules]int{classicRules: 3, normalRules: 5} {
		rd := newRound(r, 7, startPowers())
		for i := range want {
			if rd.isOver() {
				t.Fatalf("%s: over after %d deaths", r.name, i)
			}
			rd.lose(rd.newWorld(1))
		}
		if !rd.isOver() {
			t.Errorf("%s: not over after %d deaths", r.name, want)
		}
		rd.add(1234)
		rd.restart()
		if rd.lives != want || rd.score != 0 || rd.stage != 7 || rd.leg != legStage {
			t.Errorf("%s: Continue gives %+v", r.name, rd)
		}
	}
	rd := newRound(normalRules, 1, startPowers())
	rd.lives = 99
	w := rd.newWorld(1)
	roundWin(t, w)
	if rd.win(w); rd.lives != 99 {
		t.Errorf("%d lives, want at most 99", rd.lives)
	}
}

func TestRoundSkip(t *testing.T) {
	for _, tt := range []struct {
		rules     *rules
		stage     int
		leg       leg
		wantStage int
		wantLeg   leg
	}{
		{normalRules, 2, legStage, 3, legStage},
		{normalRules, 12, legStage, 13, legStage}, // With Kick and Throw.
		{classicRules, 12, legStage, 13, legStage},
		{normalRules, 26, legStage, 27, legStage}, // Mystery isn't given.
		{normalRules, 5, legStage, 5, legBonus},
		{normalRules, 5, legBonus, 6, legStage},
		{normalRules, 10, legStage, 10, legBoss},
		{normalRules, 10, legBoss, 10, legBonus},
		{classicRules, 50, legStage, 50, legEnding},
	} {
		for _, isTaken := range []bool{false, true} { // Whether the player already has the power-up.
			rd := newRound(tt.rules, tt.stage, powersAt(tt.rules, tt.stage))
			if rd.leg = tt.leg; tt.leg != legStage {
				rd.powers = powersAt(tt.rules, tt.stage+1)
			}
			rd.score = 700
			w := rd.newWorld(1)
			if up := stages[tt.stage-1].power; isTaken && tt.leg == legStage && up != powerMystery {
				w.powers.add(up)
			}
			rd.skip(w)
			if rd.stage != tt.wantStage || rd.leg != tt.wantLeg || rd.lives != tt.rules.lives || rd.score != 700 {
				t.Errorf("%s %d/%d: skipped to %+v", tt.rules.name, tt.stage, tt.leg, rd)
			}
			if want := powersAt(tt.rules, tt.stage+1); rd.powers != want {
				t.Errorf("%s %d/%d, taken %v: %+v, want %+v", tt.rules.name, tt.stage, tt.leg, isTaken, rd.powers, want)
			}
		}
	}
}

func TestRoundPowersAfterDeath(t *testing.T) {
	all := powers{Bombs: 4, Flame: 3, Speed: true, WallPass: true, Detonator: true, BombPass: true,
		FlamePass: true, Kick: true, Throw: true, Mystery: 100}
	normal := all
	normal.Mystery = 0
	classic := powers{Bombs: 4, Flame: 3, Speed: true, Kick: true, Throw: true}
	for r, want := range map[*rules]powers{classicRules: classic, normalRules: normal} {
		rd := newRound(r, 1, all)
		w := rd.newWorld(1)
		if rd.lose(w); rd.powers != want {
			t.Errorf("%s: %+v", r.name, rd.powers)
		}
	}
}

func TestRoundBossKeepsHealth(t *testing.T) {
	rd := newRound(normalRules, 10, startPowers())
	rd.leg = legBoss
	w := rd.newWorld(1)
	w.extras.boss.health = 2
	rd.lose(w)
	if w := rd.newWorld(2); w.kind != kindBoss || w.extras.boss.health != 2 {
		t.Errorf("after a death the boss has %d", w.extras.boss.health)
	}
	w = rd.newWorld(3)
	roundWin(t, w)
	rd.win(w)
	rd.stage, rd.leg = 20, legBoss
	if w := rd.newWorld(4); w.extras.boss.health != 4 {
		t.Errorf("the next boss starts with %d, want 4", w.extras.boss.health)
	}
}

// An explosion that hits the player and takes the last health of the boss is a win.
func TestRoundBossAndPlayerHitTogether(t *testing.T) {
	rd := newRound(normalRules, 10, startPowers())
	rd.leg = legBoss
	w := rd.newWorld(1)
	b := &w.extras.boss
	b.health = 1
	w.flames[w.cellOf(w.player.place)] = flameSteps
	w.flames[w.cellOf(b.place)] = flameSteps
	for w.state == statePlaying {
		w.tick(move{})
	}
	if w.state != stateWon || b.health != 0 {
		t.Fatalf("state %d, health %d", w.state, b.health)
	}
}

// A boss without health never gets saved: it comes back with 1 health.
func TestRoundBossKilledByADyingPlayer(t *testing.T) {
	rd := newRound(normalRules, 10, startPowers())
	rd.leg = legBoss
	w := rd.newWorld(1)
	w.extras.boss.health = 0
	rd.lose(w)
	if got := rd.newWorld(2); got.kind != kindBoss || got.extras.boss.health != 1 {
		t.Errorf("kind %d, health %d, want a boss with 1", got.kind, got.extras.boss.health)
	}
}
