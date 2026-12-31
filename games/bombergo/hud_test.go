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

// hudScreen returns a try with the longest values of the status line, and its two lines at 96 columns.
func hudScreen(t *testing.T, leg leg, change func(s *playScene)) (above, status string) {
	t.Helper()
	g := newTestGame(normalRules, numStages)
	g.round.leg = leg
	g.round.lives, g.round.score = maxLives, maxScore
	g.round.powers = powers{Bombs: maxBombs, Flame: maxFlame, Speed: true, WallPass: true, Detonator: true,
		BombPass: true, FlamePass: true, Kick: true, Throw: true}
	s := newPlayScene(g, g.round.newWorld(1))
	c := newPlayContext(96, 32, s)
	c.skipIntro(s)
	s.input = func(*world) move { return move{} }
	s.world.timeLeft = stageTime
	s.world.powers = g.round.powers
	s.world.powers.Mystery = mysteryTicks
	if change != nil {
		change(s)
	}
	c.wait(popTime + 1)
	lines := c.lines()
	return lines[len(lines)-2], lines[len(lines)-1]
}

const hudSymbols = "@10/10 <>5 >> [] () @> /\\ -@ @^ ??"

func TestHUDLongestValues(t *testing.T) {
	for _, tt := range []struct {
		name   string
		leg    leg
		change func(s *playScene)
		values string
	}{
		{"stage", legStage, func(s *playScene) {
			for i := range s.world.enemies {
				s.world.enemies[i] = enemy{place: placeAt(29, 11), typ: typePuff, wait: 1 << 20}
			}
		}, "200 999999999 99 50 10"},
		{"bonus", legBonus, nil, "200 999999999 99 bonus 10"}, // It fills up with enemies.
		{"boss", legBoss, nil, "200 999999999 99 boss"},
	} {
		_, status := hudScreen(t, tt.leg, tt.change)
		// Labels are left out first. Separate fields show that nothing overlaps.
		want := strings.Fields(tt.values + " " + hudSymbols + " Sound off [Esc]")
		got := strings.Fields(status)
		if tail := []string{"-", "Menu"}; len(got) > len(want) && slices.Equal(got[len(got)-2:], tail) {
			want = append(want, tail...)
		}
		got = slices.DeleteFunc(got, func(f string) bool {
			return slices.Contains([]string{"Time", "Lives", "Stage", "Enemies"}, f)
		})
		if !slices.Equal(got, want) {
			t.Errorf("%s: %q\ngot  %q\nwant %q", tt.name, status, got, want)
		}
		if n := len([]rune(status)); n > 95 {
			t.Errorf("%s: the line has no space at the end: %d columns", tt.name, n)
		}
	}
}

func TestHUDShortValues(t *testing.T) {
	g := newTestGame(normalRules, 1)
	s, c := playIn(96, 32, g, g.round.newWorld(1))
	s.input = func(*world) move { return move{} }
	c.wait(1)
	for _, want := range []string{"Time 200", "Lives 5", "Stage 1", "Enemies 6", "@1/1 <>1", "[Esc] - Menu"} {
		c.wantText(t, want)
	}
	for p := powerSpeed; p < numPowers; p++ { // Only what the player has.
		if strings.Contains(c.lines()[31], " "+powerSymbols[p]) {
			t.Errorf("%v is shown without being taken: %q", p, c.lines()[31])
		}
	}
}

func TestHUDBossHealth(t *testing.T) {
	above, _ := hudScreen(t, legBoss, nil)
	name := bosses[numWorlds].name
	bar := strings.Count(above, "█") + strings.Count(above, "▌") + strings.Count(above, "░")
	if !strings.Contains(above, name) || bar != 40 {
		t.Errorf("%q: want %q and a bar of 40, got %d", above, name, bar)
	}
	above, _ = hudScreen(t, legBoss, func(s *playScene) { s.world.extras.boss.health = 4 })
	if full, empty := strings.Count(above, "█")+strings.Count(above, "▌"), strings.Count(above, "░"); full != 20 || empty != 20 {
		t.Errorf("half health: %d full, %d empty: %q", full, empty, above)
	}
}
