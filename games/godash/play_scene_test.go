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
	"time"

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

// startCave plays until the player can move.
func startCave(t *testing.T, s *playScene, c *testContext) {
	t.Helper()
	for range 10 * gp.FPS {
		if s.world.hasPlayer() {
			return
		}
		c.wait(1)
	}
	t.Fatal("the player isn't born")
}

// next returns the context for the scene that comes after the one of c.
func (c *testContext) nextPlay(t *testing.T) (*playScene, *testContext) {
	t.Helper()
	s, ok := c.nextScene.(*playScene)
	if !ok || c.next != s.ID() || !c.isDeleted {
		t.Fatalf("no new cave: the next scene is %q", c.next)
	}
	return s, newPlayContext(c.term.Width(), c.term.Height(), s)
}

// playOn plays until the scene changes.
func (c *testContext) playOn(t *testing.T) {
	t.Helper()
	for range 60 * gp.FPS {
		if c.next != "" {
			return
		}
		c.wait(1)
	}
	t.Fatal("the scene doesn't end")
}

// TestReplayInScene plays recorded games of the original cave A and an intermission through the scene, up to
// the next cave.
func TestReplayInScene(t *testing.T) {
	examples := loadTestCaves(t, exampleFile)
	for _, cave := range []int{0, 4} {
		r := examples.caves[cave].replays[0]
		g := newTestGame(t, 0, cave, r.level)
		s := g.newScene()
		s.setWorld(newWorld(s.world.cave, r.level, r.seed))
		w, moves := s.world, r.moves
		s.input = func(_ time.Time, _ *world) action {
			a := moves[0]
			moves = moves[1:]
			return a
		}
		c := newPlayContext(80, 24, s)
		start := c.now
		for len(moves) > 0 {
			c.wait(1)
		}
		seconds := c.now.Sub(start).Seconds()
		if w.state != stateWon {
			t.Fatalf("cave %s isn't won: state %d", s.label, w.state)
		}
		if seconds < 5 || seconds > float64(w.cave.time[r.level])+5 {
			t.Errorf("cave %s took %.1f seconds", s.label, seconds)
		}
		want := w.score + w.timeBonus()
		c.playOn(t)
		if g.round.score != want || want != r.score {
			t.Errorf("cave %s: score = %d, want %d", s.label, g.round.score, r.score)
		}
		next, _ := c.nextPlay(t)
		if next.world.cave != g.round.set.caves[cave+1] || next.ID() == s.ID() {
			t.Errorf("the next cave is %s, scene %s", next.label, next.ID())
		}
	}
}

func TestSceneSteps(t *testing.T) {
	s := newTestGame(t, 0, 0, 0).newScene()
	c := newPlayContext(80, 24, s)
	startCave(t, s, c)
	x := s.world.player
	c.frame(gp.KeyDown)
	c.wait(gp.FPS)
	if s.world.player != x+mapW {
		t.Errorf("a key moves the player from %d to %d, want 1 cell down", x, s.world.player)
	}
	c.frame(gp.KeyTab)
	c.wantText(t, "Run")
	c.frame(gp.KeyUpA) // A snap.
	c.wait(gp.FPS)
	if s.world.player != x+mapW {
		t.Error("the player moves with a snap")
	}
	c.frame(gp.KeyLoX)
	c.wait(1)
	c.wantText(t, "press a direction")
}

func TestScenePause(t *testing.T) {
	s := newTestGame(t, 0, 0, 0).newScene()
	c := newPlayContext(80, 24, s)
	startCave(t, s, c)
	c.frame(gp.KeyLoP)
	n := s.world.ticks
	c.frame(gp.KeyDown)
	c.wait(gp.FPS)
	if s.world.ticks != n || len(s.game.keys.steps) != 0 {
		t.Error("the world moves or takes keys during the pause")
	}
	c.wantText(t, "PAUSE")
	c.frame(gp.KeyUpP)
	c.wait(gp.FPS)
	if s.world.ticks == n || s.pauseDlg.IsVisible() {
		t.Error("the game doesn't go on after the pause")
	}
}

func TestSceneRunsOneTickAfterSlowFrame(t *testing.T) {
	s := newTestGame(t, 0, 0, 0).newScene()
	c := newPlayContext(80, 24, s)
	startCave(t, s, c)
	n := s.world.ticks
	c.now = c.now.Add(5 * time.Second)
	c.wait(1)
	if got := s.world.ticks - n; got != 1 {
		t.Errorf("%d ticks in a slow frame, want 1", got)
	}
}

func TestSceneGiveUp(t *testing.T) {
	g := newTestGame(t, 0, 0, 0)
	s := g.newScene()
	c := newPlayContext(80, 24, s)
	for want := startLives - 1; want >= 0; want-- {
		if want == 1 { // Before the birth too.
			c.wait(5)
		} else {
			startCave(t, s, c)
		}
		c.frame(gp.KeyLoR)
		c.frame(gp.KeyLoR) // The second one has no effect.
		c.playOn(t)
		if g.round.lives != want {
			t.Fatalf("lives = %d, want %d", g.round.lives, want)
		}
		if want > 0 {
			s, c = c.nextPlay(t)
			if s.label != "A" {
				t.Fatalf("the next cave is %s, want A again", s.label)
			}
		}
	}
	if !strings.HasPrefix(c.next, "end") {
		t.Errorf("the next scene is %q, want the end", c.next)
	}
}

func TestSceneSkip(t *testing.T) {
	g := newTestGame(t, 0, 0, 0)
	g.round.score = 490
	s := g.newScene()
	c := newPlayContext(80, 24, s)
	c.frame(gp.KeyLoN) // Too early: the key can still be down from the title screen.
	startCave(t, s, c)
	if g.round.cave != 0 {
		t.Fatal("a key at the start skips the cave")
	}
	g.round.add(20)
	c.frame(gp.KeyLoP)
	c.frame(gp.KeyLoN)
	c.frame(gp.KeyUpN) // The second one has no effect.
	c.playOn(t)
	if s, _ := c.nextPlay(t); s.label != "B" || g.round.score != 490 || g.round.lives != startLives {
		t.Errorf("cave %s with %d points and %d lives follows", s.label, g.round.score, g.round.lives)
	}
}

// TestSceneSkipAfterDeath checks that a skip doesn't save the life.
func TestSceneSkipAfterDeath(t *testing.T) {
	g := newTestGame(t, 0, 0, 0)
	s := g.newScene()
	c := newPlayContext(80, 24, s)
	startCave(t, s, c)
	c.frame(gp.KeyLoR)
	c.frame(gp.KeyLoN)
	c.playOn(t)
	if g.round.cave != 0 || g.round.lives != startLives-1 {
		t.Errorf("cave %d with %d lives follows", g.round.cave, g.round.lives)
	}
}

func TestSceneTimeout(t *testing.T) {
	g := newTestGame(t, 0, 4, 0) // An intermission: no life is lost.
	s := g.newScene()
	c := newPlayContext(80, 24, s)
	startCave(t, s, c)
	s.world.timeLeft = 500
	c.wait(gp.FPS)
	c.wantText(t, "Time over")
	c.playOn(t)
	if s, _ := c.nextPlay(t); s.label != "E" || g.round.lives != startLives {
		t.Errorf("cave %s with %d lives follows", s.label, g.round.lives)
	}
}

func TestSceneLeave(t *testing.T) {
	g := newTestGame(t, 0, 0, 0)
	s := g.newScene()
	c := newPlayContext(80, 24, s)
	startCave(t, s, c)
	c.frame(gp.KeySpace)
	c.playOn(t)
	if c.next != titleID || c.isDeleted || g.scene != s {
		t.Fatalf("next = %q, deleted = %t", c.next, c.isDeleted)
	}
	s.OnActivate()
	c.next = ""
	n := s.world.ticks
	c.wait(gp.FPS)
	if s.world.ticks != n {
		t.Error("the world moves before a key")
	}
	c.wantText(t, "Press a key to continue")
	c.frame(gp.KeyDown)
	c.wait(gp.FPS)
	if s.world.ticks == n {
		t.Error("the world doesn't go on after a key")
	}

	// A try that is over can't be continued. The next one starts after that.
	c.frame(gp.KeyLoR)
	c.wait(10)
	c.frame(gp.KeySpace)
	c.playOn(t)
	if c.next != titleID || !c.isDeleted || g.scene != nil || g.round.lives != startLives-1 {
		t.Errorf("next = %q, deleted = %t, lives = %d after a death", c.next, c.isDeleted, g.round.lives)
	}
}

// TestSceneLeaveDuringBirth leaves in each frame around the birth. It costs no life, because the player can
// continue.
func TestSceneLeaveDuringBirth(t *testing.T) {
	for frames := startTime; ; frames += 3 {
		g := newTestGame(t, 0, 0, 0)
		s := g.newScene()
		c := newPlayContext(80, 24, s)
		c.wait(frames)
		isBorn := s.world.hasPlayer()
		c.frame(gp.KeySpace)
		c.playOn(t)
		if g.scene != s || g.round.lives != startLives {
			t.Errorf("after %d frames: can continue = %t, lives = %d", frames, g.scene == s, g.round.lives)
		}
		if isBorn {
			return
		}
	}
}

// TestSceneIgnoresKeysWhileLeaving checks that nothing can happen to the player during the fade, and that a
// run doesn't go on after it.
func TestSceneIgnoresKeysWhileLeaving(t *testing.T) {
	g := newTestGame(t, 0, 0, 0)
	s := g.newScene()
	c := newPlayContext(80, 24, s)
	startCave(t, s, c)
	c.frame(gp.KeyTab)
	c.frame(gp.KeyRight)
	c.frame(gp.KeySpace)
	c.frame(gp.KeyLoR)
	c.frame(gp.KeyLoP)
	c.playOn(t)
	if g.scene != s || !s.world.hasPlayer() || s.paused {
		t.Errorf("can continue = %t, player = %t, paused = %t", g.scene == s, s.world.hasPlayer(), s.paused)
	}
	if g.keys.run.dir != dirNone || !g.keys.isRun {
		t.Errorf("run = %v, run mode = %t", g.keys.run, g.keys.isRun)
	}
}

func TestSceneLeaveAfterWin(t *testing.T) {
	g := newTestGame(t, 0, 0, 1)
	s := g.newScene()
	c := newPlayContext(80, 24, s)
	startCave(t, s, c)
	s.world.state = stateWon
	want := s.world.timeBonus()
	c.wait(10)
	c.frame(gp.KeySpace)
	c.playOn(t)
	if g.round.cave != 1 || g.round.score != want || want == 0 {
		t.Errorf("cave %d and %d points, want 1 and %d", g.round.cave, g.round.score, want)
	}
}

// putPlayer moves the player to a cell, and clears it.
func putPlayer(w *world, x, y int) {
	w.cells[w.player] = elSpace
	w.player = y*mapW + x
	w.cells[w.player] = elPlayer
}

func TestCamera(t *testing.T) {
	for _, dim := range []gp.Dim{gp.MustDim(80, 24), gp.MustDim(120, 40), gp.MustDim(200, 60)} {
		for _, cave := range []int{0, 4} {
			v := testSets(t)[0].caves[cave].visible
			for _, p := range [][2]int{{v[0], v[1]}, {v[2], v[1]}, {v[0], v[3]}, {v[2], v[3]}} {
				name := fmt.Sprintf("%v, cave %d, player at %v", dim, cave, p)
				s := newTestGame(t, 0, cave, 0).newScene()
				c := newPlayContext(dim.Width(), dim.Height(), s)
				startCave(t, s, c)
				s.paused = true // Only the camera moves.
				putPlayer(s.world, p[0], p[1])
				c.wait(5 * gp.FPS)
				if r := s.focus.Rect(); !caveRect(c.camera).ContainsRect(r) {
					t.Errorf("%s: the player at %v isn't visible in %v", name, r, c.camera)
				}
				if want := min(dim.Width(), s.world.cave.sceneDim().Width()); c.camera.Width() != want {
					t.Errorf("%s: the frame is %v", name, c.camera)
				}
				// The same on the first frame of a scene.
				c.center()
				if r := s.focus.Rect(); !caveRect(c.camera).ContainsRect(r) {
					t.Errorf("%s: the player at %v isn't visible in %v at the start", name, r, c.camera)
				}
			}
		}
	}
}

// TestHUDStaysInPlace moves the camera over the whole cave and looks at the status line and the dialog.
func TestHUDStaysInPlace(t *testing.T) {
	s := newTestGame(t, 0, 0, 0).newScene()
	c := newPlayContext(80, 24, s)
	startCave(t, s, c)
	s.paused = true
	putPlayer(s.world, 1, 1)
	c.wait(3 * gp.FPS)
	dialog := func() []string {
		var rows []string
		for _, l := range c.lines()[5:18] {
			rows = append(rows, string([]rune(fmt.Sprintf("%-80s", l))[12:68]))
		}
		return rows
	}
	line, dlg := c.lines()[23], dialog()
	if !strings.Contains(line, "Lives 3") || !strings.Contains(strings.Join(dlg, "\n"), "PAUSE") {
		t.Fatalf("status line %q, dialog:\n%s", line, strings.Join(dlg, "\n"))
	}
	putPlayer(s.world, mapW-2, mapH-2)
	positions := map[int]bool{}
	for range 3 * gp.FPS {
		c.wait(1)
		positions[c.camera.X] = true
		if got := c.lines()[23]; got != line {
			t.Fatalf("status line at camera %v: %q, want %q", c.camera, got, line)
		}
		if got := dialog(); !slices.Equal(got, dlg) {
			t.Fatalf("dialog at camera %v:\n%s", c.camera, strings.Join(got, "\n"))
		}
	}
	if len(positions) < 20 {
		t.Errorf("the camera was only at %d positions", len(positions))
	}
}

func TestHUDFits(t *testing.T) {
	g := newTestGame(t, 0, 4, 4)
	g.round.score, g.round.lives = 999_999, 9
	s := g.newScene()
	s.world.collected, s.world.needed, s.world.diamondValue, s.world.timeLeft = 999, 999, 999, 999*s.world.second
	c := newPlayContext(80, 24, s)
	c.wait(1)
	want := "<> 999/999 +999 Time 999 999999 Lives 9 Cave i1/5 Step Sound off [Space] - Menu"
	line := c.lines()[23]
	if got := strings.Join(strings.Fields(line), " "); got != want {
		t.Errorf("status line = %q, want %q", line, want)
	}
}
