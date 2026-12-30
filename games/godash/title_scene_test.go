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

func newTestTitle(t *testing.T, w, h int) (*titleScene, *testContext) {
	t.Helper()
	s := newTitleScene(choice{sets: testSets(t)}, &audio{})
	s.OnActivate()
	return s, newTestContext(w, h, s.BaseScene, s.objs...)
}

func TestTitleChoice(t *testing.T) {
	s, c := newTestTitle(t, 80, 24)
	c.wait(2)
	for _, want := range []string{"Game   <  1  >", "Cave      A     Intro", "Level     1     12 diamonds, 150 s", "Press ENTER to start"} {
		c.wantText(t, want)
	}
	for _, k := range []gp.KeyboardKey{gp.KeyRight, gp.KeyDown, gp.KeyLeft, gp.KeyLeft, gp.KeyLoS, gp.KeyLoD, gp.KeyLoD} {
		c.frame(k)
	}
	for _, want := range []string{"Game      2", "Cave      O", "Level  <  3  >"} {
		c.wantText(t, want)
	}
	if s.choice.caveSet().label(s.choice.caveIndex()) != "O" {
		t.Errorf("choice = %+v", s.choice)
	}
	c.frame(gp.KeyDown) // Back to the first one.
	c.wantText(t, "Game   <  2  >")
}

func TestTitleStartsGame(t *testing.T) {
	s, c := newTestTitle(t, 120, 40)
	c.frame(gp.KeyLoN) // There is no game to replace.
	if s.isGone {
		t.Error("N starts a game although there is no other one")
	}
	s.choice.cave, s.choice.level = 2, 1
	c.frame(gp.KeyEnter)
	c.frame(gp.KeyEnter)
	s.open(c)
	first := s.game.scene
	if c.nextScene != first || c.next != first.ID() || first.label != "C" || first.world.level != 1 {
		t.Fatalf("cave %s at level %d", first.label, first.world.level)
	}

	s.OnActivate() // The player is back.
	c.wait(1)
	c.wantText(t, "ENTER to continue the game or N to start a new one")
	c.nextScene = nil
	c.frame(gp.KeyEnter)
	s.open(c)
	if s.game.scene != first || c.nextScene != nil {
		t.Error("Enter doesn't continue the game")
	}

	s.OnActivate()
	s.choice.cave = 0
	c.frame(gp.KeyLoN)
	s.open(c)
	if s.game.scene == first || s.game.scene.label != "A" {
		t.Error("N doesn't start a new game")
	}

	// The player left after a cave was over, so there is no scene, but the game goes on.
	s.game.scene = nil
	s.OnActivate()
	c.frame(gp.KeyEnter)
	s.open(c)
	if s.game.scene == nil || c.next != s.game.scene.ID() {
		t.Error("the next cave doesn't start")
	}
	s.game.round.lives = 0
	if s.canContinue() {
		t.Error("a lost game can be continued")
	}
}

// TestDemo checks that the demo on the title screen goes on for as long as it is shown.
func TestDemo(t *testing.T) {
	for seed := range uint32(numLevels) {
		w := newDemoWorld(seed)
		moving, amoebas := 0, 0
		for range demoTime / 4 { // A tick has 4 frames or more.
			w.tick(action{})
			if w.before != w.cells {
				moving++
			}
			if w.state == stateTimeout || w.state == stateDied {
				t.Fatalf("seed %d: the demo is over after %d ticks", seed, w.ticks)
			}
		}
		flies := 0
		for _, e := range w.cells {
			if e.isFirefly() || e.isButterfly() {
				flies++
			}
			if e == elAmoeba {
				amoebas++
			}
		}
		if flies != 4 || moving < w.ticks*9/10 {
			t.Errorf("seed %d: %d flies are left, and something moved in %d of %d ticks", seed, flies, moving, w.ticks)
		}
	}
}

func TestTitleSizes(t *testing.T) {
	for _, dim := range []gp.Dim{gp.MustDim(80, 24), gp.MustDim(81, 25), gp.MustDim(120, 40), gp.MustDim(160, 46), gp.MustDim(250, 90)} {
		_, c := newTestTitle(t, dim.Width(), dim.Height())
		c.wait(2 * gp.FPS)
		c.wantText(t, "Sound, quit")
		c.wantText(t, "Press ENTER to start")
		logo := false
		for range gp.FPS { // Sometimes a spark is in front of it.
			c.wait(1)
			logo = logo || strings.Contains(strings.Join(c.lines(), "\n"), "██████╗  █████╗ ███████╗██╗  ██╗")
		}
		if !logo {
			t.Errorf("%v: the logo isn't visible", dim)
		}
		if n := strings.Count(strings.Join(c.lines(), "\n"), "▀"); n < mapW*mapRows/2 {
			t.Errorf("%v: the small map isn't visible", dim)
		}
	}
}

func TestEndScenes(t *testing.T) {
	for _, isWon := range []bool{false, true} {
		for _, dim := range []gp.Dim{gp.MustDim(80, 24), gp.MustDim(250, 90)} {
			g := newTestGame(t, 0, 3, 2)
			g.round.score = 1234
			want := "Cave    D at level 3"
			if isWon {
				g.round.level = numLevels
				want = "Caves   all 20 at level 5"
			}
			s := newEndScene(g)
			c := newTestContext(dim.Width(), dim.Height(), s.BaseScene, s.objs...)
			c.frame(gp.KeySpace) // The key was still held down.
			if c.next != "" {
				t.Error("the end screen is gone in the first frame")
			}
			c.wait(20 * gp.FPS)
			c.wantText(t, "Score   001234")
			c.wantText(t, want)
			things := 0
			for _, e := range s.view.world.cells {
				if isWon && e.isDiamond() || !isWon && e.isBoulder() {
					things++
				}
			}
			if things < 20 {
				t.Errorf("won = %t: only %d things have fallen", isWon, things)
			}
			c.frame(gp.KeySpace)
			if c.next != titleID || !c.isDeleted {
				t.Errorf("Space leads to %q", c.next)
			}
		}
	}
}
