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
	"os"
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

var screenSizes = [...][2]int{{80, 24}, {100, 30}, {120, 42}, {160, 50}, {200, 60}, {320, 100}}

// writeShot writes the screen into the folder of DEEPGO_SHOTS, a character and its two colors for each place,
// so that it can be turned into a picture.
func (c *testContext) writeShot(t testing.TB, name string) {
	t.Helper()
	dir := os.Getenv("DEEPGO_SHOTS")
	if dir == "" {
		return
	}
	var sb strings.Builder
	fmt.Fprintln(&sb, c.camera.Width(), c.camera.Height())
	for y := c.camera.Y; y <= c.camera.YMax(); y++ {
		for x := c.camera.X; x <= c.camera.XMax(); x++ {
			px := c.canvas.ZPixel(x, y).Px
			bg, _ := px.Bg()
			fmt.Fprintf(&sb, "%d %06x %06x\n", px.Char, px.Fg.RGB(), bg.RGB())
		}
	}
	if err := os.WriteFile(fmt.Sprintf("%s/%s.shot", dir, name), []byte(sb.String()), 0o644); err != nil {
		t.Fatal(err)
	}
}

func newTitleContext(w, h int, s *titleScene) *testContext {
	return newTestContext(w, h, s.BaseScene, s.objs...)
}

func TestTitleStartAndContinue(t *testing.T) {
	g := newTestGame(t)
	s := newTitleScene(g)
	c := newTitleContext(80, 24, s)
	c.wait(1)
	c.wantText(t, "[Enter] Start")
	c.frame(gp.KeyEnter)
	first := g.scene
	if first == nil || c.next != first.ID() {
		t.Fatalf("Enter didn't start a game: %q", c.next)
	}

	// Back on the title, Enter continues the same game.
	c.next = ""
	c.wait(1)
	c.wantText(t, "[Enter] Continue")
	c.wantText(t, "[N] New game")
	c.frame(gp.KeyEnter)
	if g.scene != first || c.next != first.ID() {
		t.Errorf("Enter didn't continue: %q", c.next)
	}
	c.frame(gp.KeyLoN)
	if g.scene == first || c.next != g.scene.ID() {
		t.Errorf("N didn't start a new game: %q", c.next)
	}
}

func TestTitleEndless(t *testing.T) {
	g := newTestGame(t)
	s := newTitleScene(g)
	c := newTitleContext(80, 24, s)
	g.progress.BestRound = endlessAfter - 1
	c.frame(gp.KeyLoE)
	c.wantText(t, "[E] Endless: win round 6")
	if g.scene != nil || c.next != "" {
		t.Fatal("E started the endless rounds too early")
	}
	g.progress.BestRound = endlessAfter
	c.frame(gp.KeyUpE)
	if g.scene == nil || !g.isEndless() || g.shownNumber() != 1 {
		t.Fatalf("E didn't start the first endless round: %d", g.number)
	}
}

// TestTitleLayout checks that the parts of the title don't overlap, and that all texts are whole.
func TestTitleLayout(t *testing.T) {
	for _, size := range screenSizes {
		w, h := size[0], size[1]
		t.Run(fmt.Sprintf("%dx%d", w, h), func(t *testing.T) {
			l := layoutTitle(w, h)
			if l.logoY <= l.ground || l.logoY+l.logoH > l.menu.Y {
				t.Errorf("the name is in rows %d to %d, the grass in %d, the menu from %d", l.logoY, l.logoY+l.logoH, l.ground, l.menu.Y)
			}
			if l.menu.YMax() >= h || l.demo.Height() > 0 && (l.demo.Y <= l.menu.YMax() || l.demo.YMax() >= h) {
				t.Errorf("menu %v and demo %v in %d rows", l.menu, l.demo, h)
			}
			b := nameBurrow(l)
			for sy := range b.h {
				for x := range b.w {
					dist, _ := b.cell(x, sy)
					if dist <= 0 && (x < 1 || x >= w-1 || sy < l.logoY*2 || sy >= (l.logoY+l.logoH)*2) {
						t.Fatalf("the name is outside of its place at %d, %d", x, sy/2)
					}
				}
			}

			g := newTestGame(t)
			g.progress.HighScore, g.progress.BestRound = 99999999, numRounds
			for i := range g.progress.Relics {
				g.progress.Relics[i] = i%3 == 0
			}
			s := newTitleScene(g)
			c := newTitleContext(w, h, s)
			c.wait(digFrames / 2)
			c.writeShot(t, fmt.Sprintf("title-dig-%dx%d", w, h))
			c.wait(digFrames/2 + fillFrames + 6*gp.FPS)
			c.writeShot(t, fmt.Sprintf("title-%dx%d", w, h))
			g.scene = g.newScene()
			g.snd.toggle()
			c.wait(2)
			for _, want := range []string{"[Enter] Continue   [N] New game   [E] Endless   [Q] Quit",
				"High score 99999999      Best round 24      Sound off", "Relics  ◆ · · ◆"} {
				c.wantText(t, want)
			}
		})
	}
}

// TestDemo lets the round of the title play for a long time, over several rounds.
func TestDemo(t *testing.T) {
	g := newTestGame(t)
	s := newTitleScene(g)
	c := newTitleContext(80, 24, s)
	before := s.demo.index
	c.wait(3 * (demoFrames + demoRest))
	if s.demo.index == before {
		t.Error("the demo didn't go on to another round")
	}
}

func TestTitleResize(t *testing.T) {
	g := newTestGame(t)
	s := newTitleScene(g)
	c := newTitleContext(80, 24, s)
	for _, size := range [...][2]int{{80, 24}, {200, 60}, {80, 24}, {121, 43}, {320, 100}, {80, 24}} {
		c.term = gp.MustDim(size[0], size[1])
		s.demo.x, s.demo.y = sceneW, roundH*cellH // Far away from the lamplighter.
		c.wait(3)
	}
}
