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

// specStages is a second copy of the stage table, as it is in spec.md.
const specStages = `
| 1 | 6 | | | | | | | | 6 | 2 Flame |
| 2 | 3 | 3 | | | | | | | 6 | 1 Bomb |
| 3 | 2 | 2 | 2 | | | | | | 6 | 5 Detonator |
| 4 | 1 | 1 | 2 | 2 | | | | | 6 | 3 Speed |
| 5 | | 4 | 3 | | | | | | 7 | 1 Bomb |
| 6 | | 2 | 3 | 2 | | | | | 7 | 1 Bomb |
| 7 | | 2 | 3 | | 2 | | | | 7 | 2 Flame |
| 8 | | 1 | 2 | 4 | | | | | 7 | 5 Detonator |
| 9 | | 1 | 1 | 4 | | 1 | | | 7 | 6 Bomb pass |
| 10 | | 1 | 1 | 1 | 1 | 3 | | | 7 | 4 Wall pass |
| 11 | | 1 | 2 | 3 | 1 | 1 | | | 8 | 1 Bomb |
| 12 | | 1 | 1 | 1 | 1 | 4 | | | 8 | 1 Bomb |
| 13 | | | 3 | 3 | | 2 | | | 8 | 5 Detonator |
| 14 | | | | | 7 | | 1 | | 8 | 6 Bomb pass |
| 15 | | | 1 | 3 | | 3 | 1 | | 8 | 2 Flame |
| 16 | | | | 3 | | 4 | 1 | | 8 | 4 Wall pass |
| 17 | | | 5 | | | 2 | 1 | | 8 | 1 Bomb |
| 18 | 3 | 3 | | | | | 2 | | 8 | 6 Bomb pass |
| 19 | 1 | 1 | 3 | | 1 | | 2 | | 8 | 1 Bomb |
| 20 | | 1 | 1 | 1 | 1 | 2 | 2 | | 8 | 5 Detonator |
| 21 | | | | | 3 | 4 | 2 | | 9 | 6 Bomb pass |
| 22 | | | 4 | 3 | | 1 | 1 | | 9 | 5 Detonator |
| 23 | | | 2 | 2 | 2 | 2 | 1 | | 9 | 1 Bomb |
| 24 | | | 1 | 1 | 2 | 4 | 1 | | 9 | 5 Detonator |
| 25 | | 2 | 1 | 1 | 2 | 2 | 1 | | 9 | 6 Bomb pass |
| 26 | 1 | 1 | 1 | 1 | 2 | 2 | 1 | | 9 | 8 Mystery |
| 27 | 1 | 1 | | | 1 | 5 | 1 | | 9 | 2 Flame |
| 28 | | 1 | 3 | 3 | | 1 | 1 | | 9 | 1 Bomb |
| 29 | | | | | 5 | 2 | 2 | | 9 | 5 Detonator |
| 30 | | | 3 | 2 | 2 | 1 | 1 | | 9 | 7 Flame pass |
| 31 | | 2 | 2 | 2 | 2 | 2 | | | 10 | 4 Wall pass |
| 32 | | 1 | 1 | 3 | | 4 | 1 | | 10 | 1 Bomb |
| 33 | | | 2 | 2 | 1 | 3 | 2 | | 10 | 5 Detonator |
| 34 | | | 2 | 3 | | 3 | 2 | | 10 | 8 Mystery |
| 35 | | | 2 | 1 | 1 | 3 | 2 | | 9 | 6 Bomb pass |
| 36 | | | 2 | 2 | | 3 | 3 | | 10 | 7 Flame pass |
| 37 | | | 2 | 1 | 1 | 3 | 3 | | 10 | 5 Detonator |
| 38 | | | 2 | 2 | | 3 | 3 | | 10 | 2 Flame |
| 39 | | | 1 | 1 | 2 | 2 | 4 | | 10 | 4 Wall pass |
| 40 | | | 1 | 2 | | 3 | 4 | | 10 | 8 Mystery |
| 41 | | | 1 | 1 | 1 | 3 | 4 | | 10 | 5 Detonator |
| 42 | | | | 1 | 1 | 3 | 5 | | 10 | 4 Wall pass |
| 43 | | | | 1 | 1 | 2 | 6 | | 10 | 6 Bomb pass |
| 44 | | | | 1 | 1 | 2 | 6 | | 10 | 5 Detonator |
| 45 | | | | | 2 | 2 | 6 | | 10 | 8 Mystery |
| 46 | | | | | 2 | 2 | 6 | | 10 | 4 Wall pass |
| 47 | | | | | 2 | 2 | 6 | | 10 | 6 Bomb pass |
| 48 | | | | | 1 | 2 | 6 | 1 | 10 | 5 Detonator |
| 49 | | | | | 2 | 1 | 6 | 1 | 10 | 7 Flame pass |
| 50 | | | | | 2 | 1 | 5 | 2 | 10 | 8 Mystery |
`

func TestStageTable(t *testing.T) {
	rows := strings.Fields(strings.ReplaceAll(strings.TrimSpace(specStages), " ", "_"))
	if len(rows) != numStages {
		t.Fatalf("%d rows in the table, want %d", len(rows), numStages)
	}
	for i, row := range rows {
		cols := strings.Split(strings.Trim(row, "|"), "|")
		num := func(col int) int {
			field, _, _ := strings.Cut(strings.Trim(cols[col], "_"), "_")
			n, _ := strconv.Atoi(field) // An empty column is 0.
			return n
		}
		if num(0) != i+1 {
			t.Fatalf("row %d is for stage %d", i+1, num(0))
		}
		s, sum := stages[i], 0
		for typ := range numTypes {
			sum += int(s.enemies[typ])
			if int(s.enemies[typ]) != num(typ+1) {
				t.Errorf("stage %d: %d enemies of type %d, want %d", i+1, s.enemies[typ], typ+1, num(typ+1))
			}
		}
		if sum != num(9) || sum > maxEnemies {
			t.Errorf("stage %d: %d enemies, want %d", i+1, sum, num(9))
		}
		if int(s.power) != num(10) || int(s.exitType()) != num(10) {
			t.Errorf("stage %d: power-up %v, want number %d", i+1, s.power, num(10))
		}
	}
}

func TestEnemyTypeTable(t *testing.T) {
	// Units per second are tested with the enemies, where they move.
	want := []struct {
		name        string
		points      int
		passesBrick bool
	}{
		{"Puff", 100, false}, {"Drip", 200, false}, {"Keg", 400, false}, {"Grin", 800, false},
		{"Gloop", 1000, true}, {"Wisp", 2000, true}, {"Fang", 4000, false}, {"Spark", 8000, true},
	}
	for i, tc := range want {
		typ := enemyType(i + 1)
		if typ.String() != tc.name || killPoints[i] != tc.points || enemyTypes[typ].passesBrick != tc.passesBrick {
			t.Errorf("type %d: %v, %d points, passes bricks %v, want %+v",
				typ, typ, killPoints[i], enemyTypes[typ].passesBrick, tc)
		}
	}
}

func TestPointsList(t *testing.T) {
	const want = "100 200 400 800 1000 2000 4000 8000 10000 20000 40000 80000 100000 200000 400000 800000"
	var got []string
	for _, p := range killPoints {
		got = append(got, strconv.Itoa(p))
	}
	if s := strings.Join(got, " "); s != want {
		t.Errorf("points %s, want %s", s, want)
	}
}

func TestPowerUpTable(t *testing.T) {
	names := []string{"Bomb", "Flame", "Speed", "Wall pass", "Detonator", "Bomb pass", "Flame pass", "Mystery"}
	all := startPowers()
	for i, name := range names {
		if got := power(i + 1).String(); got != name {
			t.Errorf("power-up %d is %q, want %q", i+1, got, name)
		}
		all.add(power(i + 1))
	}
	want := powers{
		Bombs: 2, Flame: 2, Speed: true, WallPass: true, Detonator: true, BombPass: true, FlamePass: true,
		Mystery: 2040,
	}
	if all != want {
		t.Errorf("all power-ups once give %+v, want %+v", all, want)
	}
	for range 20 {
		all.add(powerBomb)
		all.add(powerFlame)
	}
	if all.Bombs != 10 || all.Flame != 5 {
		t.Errorf("%d bombs and range %d, want the limits 10 and 5", all.Bombs, all.Flame)
	}

	all.Kick, all.Throw = true, true
	for _, tc := range []struct {
		rules *rules
		want  powers
	}{
		{classicRules, powers{Bombs: 10, Flame: 5, Speed: true, Kick: true, Throw: true}},
		{normalRules, powers{
			Bombs: 10, Flame: 5, Speed: true, WallPass: true, Detonator: true, BombPass: true, FlamePass: true,
			Kick: true, Throw: true,
		}},
	} {
		if got := all.afterDeath(tc.rules); got != tc.want {
			t.Errorf("%s: after a death %+v, want %+v", tc.rules.name, got, tc.want)
		}
	}
}

func TestStageNumbers(t *testing.T) {
	for _, tc := range []struct{ stage, bricks, world int }{
		{1, 52, 1}, {10, 70, 1}, {11, 72, 2}, {25, 100, 3}, {41, 132, 5}, {50, 150, 5},
	} {
		if numBricks(tc.stage) != tc.bricks || worldOf(tc.stage) != tc.world {
			t.Errorf("stage %d: %d bricks in world %d, want %+v", tc.stage, numBricks(tc.stage), worldOf(tc.stage), tc)
		}
	}
	if classicRules.lives != 3 || normalRules.lives != 5 || !classicRules.isClassic || normalRules.isClassic {
		t.Error("Classic has 3 lives and Normal 5")
	}
}
