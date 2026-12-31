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

	gp "github.com/nivanov/ghostplay"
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

// fxScene returns a play scene after its intro, on an arena without bricks and enemies but the given ones.
func fxScene(t testing.TB, stage int) (*playScene, *testContext) {
	g := newTestGame(normalRules, stage)
	g.round.powers.Bombs, g.round.powers.Flame, g.round.powers.Detonator = 8, 3, false
	s := newPlayScene(g, g.round.newWorld(3))
	s.input = func(*world) move { return move{} }
	c := newPlayContext(120, 40, s)
	c.skipIntro(s)
	w := s.world
	w.enemies = [maxEnemies]enemy{}
	for i := range w.w * w.h {
		if w.tiles[i] == tileBrick && i%3 != 0 {
			w.tiles[i] = tileFloor
		}
	}
	return s, c
}

// snapAt writes pictures at the given frames from now.
func snapAt(t *testing.T, c *testContext, name string, frames ...int) {
	for i := 1; i <= slices.Max(frames); i++ {
		c.wait(1)
		if slices.Contains(frames, i) {
			c.snap(t, fmt.Sprintf("%s-%02d", name, i))
		}
	}
}

func TestSnapFxChain(t *testing.T) {
	if *snapDir == "" {
		t.Skip("needs -snap")
	}
	for nr := 1; nr <= numWorlds; nr++ {
		s, c := fxScene(t, nr*10-6)
		w := s.world
		s.game.round.powers.Bombs, w.powers.Bombs = 10, 10
		for i, x := range []int{3, 5, 7, 9, 11, 11, 9, 7, 5, 3} {
			cell := w.cell(x, 3)
			if i >= 5 {
				cell = w.cell(x, 5)
			}
			w.tiles[cell], w.extras.ground[cell] = tileFloor, groundPlain
			w.addBomb(cell, 40+9*i, false)
		}
		w.player.place = placeAt(1, 7)
		w.tiles[w.cellOf(w.player.place)] = tileFloor
		snapAt(t, c, fmt.Sprintf("chain%d", nr), 12, 21, 24, 30, 38, 55, 90)
	}
}

func TestSnapFxDeaths(t *testing.T) {
	if *snapDir == "" {
		t.Skip("needs -snap")
	}
	s, c := fxScene(t, 4)
	w := s.world
	var events []event
	for i := range numTypes {
		x, y := 3+4*(i%4), 3+4*(i/4)
		cell := w.cell(x, y)
		w.tiles[cell] = tileFloor
		events = append(events, event{kind: evKill, cell: cell, typ: enemyType(i + 1), n: 100 * (i + 1)})
	}
	w.player.place = placeAt(1, 1)
	c.wait(3)
	s.showEvents(c, events)
	snapAt(t, c, "death", 1, 5, 9, 14, 22, 32)
}

func TestSnapFxBoss(t *testing.T) {
	if *snapDir == "" {
		t.Skip("needs -snap")
	}
	g := newTestGame(normalRules, 20)
	s := newPlayScene(g, newBossWorld(normalRules, 20, g.round.powers, 3, 0))
	s.input = func(*world) move { return move{} }
	c := newPlayContext(120, 40, s)
	c.skipIntro(s)
	w := s.world
	c.wait(3)
	w.extras.boss.health, w.extras.boss.dying = 0, bossDeathTicks
	s.showEvents(c, []event{{kind: evBossDead, cell: w.cellOf(w.extras.boss.place), n: 20000}})
	snapAt(t, c, "boss", 6, 20, 45, 75, 100, 130)
}

func TestSnapFxMisc(t *testing.T) {
	if *snapDir == "" {
		t.Skip("needs -snap")
	}
	s, c := fxScene(t, 4)
	w := s.world
	exit := w.cell(11, 5)
	w.tiles[exit] = tileExit
	w.player.place = placeAt(5, 5)
	w.enemies[0] = enemy{place: placeAt(1, 9), typ: typePuff, wait: 100000}
	s.showEvents(c, []event{{kind: evExitFound, cell: exit}})
	c.wait(40)
	c.snap(t, "exit-locked")
	w.enemies = [maxEnemies]enemy{}
	s.showEvents(c, []event{{kind: evKill, cell: w.cell(3, 3), typ: typePuff, n: 100}, {kind: evAllDead}})
	snapAt(t, c, "exit-found", 18, 26, 34, 60)
	w.powers.Mystery = 2000
	s.input = func(*world) move { return move{dir: dirRight} }
	snapAt(t, c, "mystery", 24)
	s.input = func(*world) move { return move{} }
	s.showEvents(c, []event{{kind: evPowerTaken, cell: w.cellOf(w.player.place), n: int(powerFlame)}})
	snapAt(t, c, "taken", 8, 20, 30)
	s.showEvents(c, []event{{kind: evTimeOver}, {kind: evEnemy, cell: w.cell(7, 3), typ: typeSpark}, {kind: evEnemy, cell: w.cell(9, 7), typ: typeSpark}})
	w.timeLeft = 0
	s.showEvents(c, []event{{kind: evEnemy, cell: w.cell(7, 3), typ: typeSpark}, {kind: evEnemy, cell: w.cell(9, 7), typ: typeSpark}})
	snapAt(t, c, "time", 9, 40, 58)
	w.powers.Mystery = 0
	s.showEvents(c, []event{{kind: evPlayerDied, cell: w.cellOf(w.player.place)}})
	snapAt(t, c, "died", 2, 12, 30)
	_ = gp.FPS
}
