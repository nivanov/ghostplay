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
	"testing"

	gp "github.com/nivanov/ghostplay"
	"github.com/nivanov/ghostplay/prefabs/shaders"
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

func TestLightOfCave(t *testing.T) {
	s := newTestGame(t, 0, 0, 0).newScene()
	c := newPlayContext(80, 24, s)
	startCave(t, s, c)
	s.world.cells = cells{}
	for i := range s.world.cells {
		s.world.cells[i] = elSteel
	}
	putPlayer(s.world, 2, 2)
	c.wait(gp.FPS)
	want := shaders.ToRGB(s.skin.steelBg)
	near := shaders.BgOf(c.canvas.ZPixel(1*cellW, 2*cellH).Px)
	far := shaders.BgOf(c.canvas.ZPixel(c.camera.XMax(), 2*cellH).Px)
	if near.R < 1.2*want.R {
		t.Errorf("the lamp doesn't make the steel brighter: %v, want more than %v", near, want)
	}
	if far.R < 0.7*want.R || far.R > want.R {
		t.Errorf("the steel without light is %v, want 70%% to 100%% of %v", far, want)
	}

	hud := shaders.BgOf(c.canvas.ZPixel(c.camera.X+1, c.camera.YMax()).Px)
	s.paused = true
	c.wait(gp.FPS)
	if dark := shaders.BgOf(c.canvas.ZPixel(c.camera.X, c.camera.Y).Px); dark.R > 0.7*far.R {
		t.Errorf("the cave isn't dark during the pause: %v", dark)
	}
	if bg := shaders.BgOf(c.canvas.ZPixel(c.camera.X+1, c.camera.YMax()).Px); bg != hud {
		t.Error("the light changes the status line")
	}
}

// TestPauseShowsOutlines checks that a boulder shines during a pause, and that the cave looks as before after it.
func TestPauseShowsOutlines(t *testing.T) {
	s := newTestGame(t, 0, 0, 0).newScene()
	c := newPlayContext(80, 24, s)
	startCave(t, s, c)
	s.world.cells = cells{}
	s.world.cells[2*mapW+2] = elBoulder
	s.world.cells[3*mapW+2] = elSteel
	putPlayer(s.world, 10, 2)
	c.wait(gp.FPS)
	outline := func() float32 { // How much the color of outlines is stronger than red.
		most := float32(0)
		for x, y := range gp.NewRect(2*cellW, 2*cellH, gp.MustDim(cellW, cellH)).Points() {
			bg := shaders.BgOf(c.canvas.ZPixel(x, y).Px)
			most = max(most, bg.G+bg.B-2*bg.R)
		}
		return most
	}
	before := outline()
	s.paused = true
	c.wait(gp.FPS)
	if during := outline(); during < before+0.1 {
		t.Errorf("the boulder has no outline: %.2f during the pause, %.2f before it", during, before)
	}
	s.paused, s.isWaiting = false, true
	c.wait(gp.FPS)
	if after := outline(); after > before+0.05 { // The light of the lamp flickers.
		t.Errorf("the boulder still has an outline: %.2f, and %.2f before the pause", after, before)
	}
}

func TestLightMap(t *testing.T) {
	var m shaders.LightMap
	m.Reset(gp.NewRect(-3, 5, gp.MustDim(20, 10)), shaders.RGB{})
	m.Add(5, 10, 6, shaders.RGB{R: 1, G: 1, B: 1})
	m.Add(500, 500, 3, shaders.RGB{R: 1, G: 1, B: 1}) // Outside.
	if m.At(5, 10).R < 0.9 || m.At(5, 7).R >= m.At(5, 9).R || m.At(-3, 5).R != 0 {
		t.Errorf("light: %v in the center, %v above, %v in the corner", m.At(5, 10), m.At(5, 7), m.At(-3, 5))
	}
}

func TestUrgentTimeIsRed(t *testing.T) {
	s := newTestGame(t, 0, 0, 0).newScene()
	c := newPlayContext(80, 24, s)
	startCave(t, s, c)
	s.world.timeLeft = 5000
	most := float32(0)
	for range gp.FPS {
		c.wait(1)
		bg := shaders.BgOf(c.canvas.ZPixel(c.camera.X, c.camera.Y+10).Px)
		most = max(most, bg.R-bg.G)
	}
	if most < 0.3 {
		t.Errorf("the edge of the cave isn't red with 5 seconds left: %f", most)
	}
}

// TestIris checks that the cave is dark and the status line is still there at the end of a try.
func TestIris(t *testing.T) {
	s := newTestGame(t, 0, 0, 0).newScene()
	c := newPlayContext(80, 24, s)
	c.wait(gp.FPS)
	s.lose()
	c.wait(closeTime)
	for x, y := range caveRect(c.camera).Points() {
		if px := c.canvas.ZPixel(x, y).Px; px != bgPx {
			t.Fatalf("pixel %d,%d is %v when the cave is closed", x, y, px)
		}
	}
	c.wantText(t, "Lives 2")
}
