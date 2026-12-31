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

// playedGame returns a game whose first round has ended with a score, and the number of the round.
func playedGame(t testing.TB, number int) *game {
	t.Helper()
	g := newTestGame(t)
	g.scene = g.newScene()
	g.number = number
	g.scene.world().score, g.scene.world().lives = 4200, 2
	g.score, g.lives = 4200, 2
	return g
}

func newEndContext(w, h int, s *endScene) *testContext {
	return newTestContext(w, h, s.BaseScene, s.objs...)
}

func TestGameOverScene(t *testing.T) {
	for _, key := range []gp.KeyboardKey{gp.KeyEnter, gp.KeySpace} {
		g := playedGame(t, 2)
		s := newGameOverScene(g)
		if g.scene != nil || g.progress.HighScore != 4200 {
			t.Fatalf("the game is still there, or the high score is %d", g.progress.HighScore)
		}
		c := newEndContext(80, 24, s)
		c.frame(key)
		if c.next != "" {
			t.Fatal("a held key ends the screen at once")
		}
		c.wait(endKeyDelay)
		c.frame(key)
		switch {
		case key == gp.KeySpace && (c.next != titleID || g.scene != nil):
			t.Errorf("Space went to %q", c.next)
		case key == gp.KeyEnter && (g.scene == nil || c.next != g.scene.ID() || g.number != 1 || g.score != 0):
			t.Errorf("Enter didn't start a new game: %q", c.next)
		}
	}
}

func TestWinScene(t *testing.T) {
	for _, key := range []gp.KeyboardKey{gp.KeyEnter, gp.KeySpace} {
		g := playedGame(t, 2) // The last of the 2 made rounds.
		c := newEndContext(80, 24, newWinScene(g))
		c.wait(endKeyDelay)
		c.frame(key)
		if g.scene == nil || !g.isEndless() || g.shownNumber() != 1 || g.scene.world() == nil {
			t.Fatalf("the endless rounds don't follow, round %d", g.number)
		}
		if g.score != 4200 || g.lives != 2 {
			t.Errorf("score %d and %d lives", g.score, g.lives)
		}
		want := g.scene.ID()
		if key == gp.KeySpace {
			want = titleID
		}
		if c.next != want {
			t.Errorf("%v went to %q, want %q", key, c.next, want)
		}
	}
}

func TestEndSizes(t *testing.T) {
	for _, size := range screenSizes {
		w, h := size[0], size[1]
		for _, isWon := range []bool{false, true} {
			g := playedGame(t, 2)
			name := "over"
			s := (*endScene)(nil)
			if isWon {
				name, s = "win", newWinScene(g)
			} else {
				s = newGameOverScene(g)
			}
			c := newEndContext(w, h, s)
			c.wait(2 * gp.FPS)
			c.writeShot(t, fmt.Sprintf("%s-early-%dx%d", name, w, h))
			c.wait(3 * gp.FPS)
			c.writeShot(t, fmt.Sprintf("%s-mid-%dx%d", name, w, h))
			c.wait(5 * gp.FPS)
			c.writeShot(t, fmt.Sprintf("%s-%dx%d", name, w, h))
			c.wantText(t, "Score 4200    Round 2    High score 4200")
			c.wantText(t, "[Space] Title")
		}
	}
}
