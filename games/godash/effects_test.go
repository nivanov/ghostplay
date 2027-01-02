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
	"strings"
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

// TestEventsHaveEffects checks that something is shown for each event that the player should notice.
func TestEventsHaveEffects(t *testing.T) {
	silent := map[eventKind]bool{evStart: true, evStep: true}
	for kind := range numEvents {
		s := newTestGame(t, 0, 7, 0).newScene()
		c := newPlayContext(80, 24, s)
		startCave(t, s, c)
		s.world.doing = action{dir: dirRight}
		s.fx.Clear()
		c.added = nil
		s.showEffects(c, event{kind: kind, cell: s.world.player, n: 1})
		fx := s.fx
		hasEffect := len(fx.Emit(nil)) > 0 || fx.NumFlashes() > 0
		if want := !silent[kind] && kind != evAmoebaBig && kind != evAmoebaEnclosed; hasEffect != want {
			t.Errorf("event %d: effect = %t, want %t", kind, hasEffect, want)
		}
		if hasPoints := len(c.added) > 0; hasPoints != (kind == evDiamond) {
			t.Errorf("event %d: points = %t", kind, hasPoints)
		}
	}
}

func TestAmoebaEndHasEffects(t *testing.T) {
	s := newTestGame(t, 0, 0, 0).newScene()
	c := newPlayContext(80, 24, s)
	startCave(t, s, c)
	for i := range s.world.cells {
		s.world.cells[i] = elAmoeba
	}
	s.fx.Clear()
	s.showEffects(c, event{kind: evAmoebaEnclosed})
	if n := len(s.fx.Emit(nil)); n < maxPuffs || n > 8*maxPuffs {
		t.Errorf("%d particles for a cave full of amoeba", n)
	}
}

func TestEffectsOutsideOfFrame(t *testing.T) {
	s := newTestGame(t, 0, 0, 0).newScene()
	c := newPlayContext(80, 24, s)
	startCave(t, s, c)
	s.fx.Clear()
	s.showEffects(c, event{kind: evExplosion, cell: mapSize - mapW - 2})
	if len(s.fx.Emit(nil)) > 0 || s.fx.Waves().IsShaking() {
		t.Error("an explosion that can't be seen has effects")
	}
}

func TestExitArrow(t *testing.T) {
	s := newTestGame(t, 0, 0, 0).newScene() // The exit is at the right side.
	c := newPlayContext(80, 24, s)
	startCave(t, s, c)
	c.wait(1)
	if _, _, _, ok := s.exitArrow(c.camera); ok {
		t.Error("there is an arrow to a closed exit")
	}
	s.world.events = s.world.events[:0]
	s.world.openExit()
	found := false
	for range gp.FPS {
		c.wait(1)
		for _, l := range c.lines() {
			found = found || strings.HasSuffix(l, ">>")
		}
	}
	if !found {
		t.Error("no arrow to the open exit at the right edge")
	}
	for i, e := range s.world.cells {
		if e == elExitOpen {
			putPlayer(s.world, i%mapW-1, i/mapW)
		}
	}
	c.wait(5 * gp.FPS)
	if _, _, text, ok := s.exitArrow(c.camera); ok {
		t.Errorf("there is an arrow %q although the exit is visible", text)
	}
}

// TestShakeKeepsHUD checks that waves and shaking don't move the status line.
func TestShakeKeepsHUD(t *testing.T) {
	s := newTestGame(t, 0, 0, 0).newScene()
	c := newPlayContext(80, 24, s)
	startCave(t, s, c)
	c.wait(1)
	s.world.second = 1 << 40 // The time in the status line doesn't change.
	line := func() string { return strings.Join(strings.Fields(c.lines()[23]), " ") }
	c.wait(1)
	before, at := line(), strings.Index(c.lines()[23], "Lives")
	s.showEffects(c, event{kind: evPlayerDied, cell: s.world.player})
	for range 20 {
		c.wait(1)
		if got := line(); got != before || strings.Index(c.lines()[23], "Lives") != at {
			t.Fatalf("status line = %q, want %q", got, before)
		}
	}
}

func TestNewLifeGlows(t *testing.T) {
	g := newTestGame(t, 0, 3, 0) // An intermission follows.
	s := g.newScene()
	c := newPlayContext(80, 24, s)
	startCave(t, s, c)
	g.round.add(pointsALife)
	c.wait(2)
	if s.hud.lifeGlow == 0 {
		t.Error("no glow for a new life")
	}
	c.wait(2 * lifeGlowTime)
	s.world.state, s.world.timeLeft = stateWon, 0
	c.playOn(t)
	if s, _ := c.nextPlay(t); s.label != "i1" || s.hud.lifeGlow == 0 {
		t.Errorf("cave %s: no glow for the life at the start of an intermission", s.label)
	}
}
