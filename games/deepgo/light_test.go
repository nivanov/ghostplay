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

func TestWallStopsLight(t *testing.T) {
	w := newWorld(playTestRound(t), 1)
	var s shadows
	// The open row 1 goes from x 1 to 11, the rest of row 1 is earth.
	s.reset(w)
	lx, ly := float32(2*cellW+2), float32(cellH+1)
	for _, tt := range []struct {
		name string
		x, y int
		want float32
	}{
		{"along the tunnel", 10*cellW + 1, cellH, 1},
		{"the face of the wall at its end", 12 * cellW, cellH, 1},
		{"behind the face", 13 * cellW, cellH, 0},
		{"the floor", 5 * cellW, 2 * cellH, 1},
		{"below the floor", 5 * cellW, 3 * cellH, 0},
	} {
		if got := s.seen(lx, ly, tt.x, tt.y); got != tt.want {
			t.Errorf("%s: %v, want %v", tt.name, got, tt.want)
		}
	}
	// A creature throws a shadow, and is lit itself.
	s.addBody(6*cellW, cellH)
	if got := s.seen(lx, ly, 9*cellW, cellH); got != creatureShade {
		t.Errorf("behind the creature: %v", got)
	}
	if got := s.seen(lx, ly, 6*cellW+1, cellH); got != 1 {
		t.Errorf("on the creature: %v", got)
	}
}

func TestLightMap(t *testing.T) {
	var m shaders.LightMap
	m.Reset(gp.NewRect(0, 0, gp.MustDim(20, 10)), shaders.RGB{R: 0.5, G: 0.5, B: 0.5})
	addLight(&m, 10, 5, 8, shaders.RGB{R: 1, G: 1, B: 1}, func(x, _ int) float32 {
		if x < 10 {
			return 0
		}
		return 1
	})
	if m.At(8, 5).R != 0.5 || m.At(11, 5).R <= 0.5 {
		t.Errorf("light %v and %v", m.At(8, 5), m.At(11, 5))
	}
}

// Creatures, walls, gas and props can be seen in the dark too.
func TestSeenInTheDark(t *testing.T) {
	g := newGame([]*round{busyRound(t)}, 1, 1, &silence{}, &progress{})
	s := g.newScene()
	c := newPlayContext(120, 42, s)
	sleep(s.world())
	s.clock.hold = 1 << 30
	c.wait(cardFrames + 40)
	s.world().lantern = lantern{state: lanternFlies, at: pos{2, 1}, prev: pos{2, 1}, dir: dirRight}
	c.wait(20)
	for _, cr := range s.world().creatures {
		x, y := cr.at.x*cellW, cr.at.y*cellH
		if cr.at.y < 9 { // Near the lantern, it isn't dark.
			continue
		}
		best := 0.0
		for dx := range cellW {
			for dy := range cellH {
				if px := c.canvas.ZPixel(x+dx, y+dy).Px; px.Char != ' ' {
					bg, _ := px.Bg()
					best = max(best, contrast(px.Fg, bg))
				}
			}
		}
		if best < minContrast {
			t.Errorf("creature %d at %v: contrast %.1f", cr.id, cr.at, best)
		}
	}
	// The rock of the border.
	px := c.canvas.ZPixel(0, playH-1).Px
	bg, _ := px.Bg()
	if px.Char == ' ' || contrast(px.Fg, bg) < 1.8 {
		t.Errorf("rock: %q with contrast %.1f", px.Char, contrast(px.Fg, bg))
	}
}

// TestSonar checks that a ring runs over the round when the lantern is back, and lights the edges of a tunnel.
func TestSonar(t *testing.T) {
	s := newTestGame(t).newScene()
	c := newPlayContext(sceneW, playH+hudH, s)
	c.wait(cardFrames + 60)
	sleep(s.world())
	c.frame(gp.KeyLoZ)
	if s.round.sonar.left != 0 {
		t.Fatal("the ring starts with the throw")
	}
	for range 10 * gp.FPS {
		if s.round.sonar.left > 0 {
			break
		}
		c.wait(1)
	}
	if s.round.sonar.left != sonarLife {
		t.Fatalf("the ring has %d frames left when the lantern is back, want %d", s.round.sonar.left, sonarLife)
	}
	// The end of the open row.
	x, y := 12*cellW-1, cellH
	cold := func() float32 {
		bg, _ := c.canvas.ZPixel(x, y).Px.Bg()
		return shaders.ToRGB(bg).B - shaders.ToRGB(bg).R
	}
	before, most := cold(), float32(0)
	for range sonarLife {
		c.wait(1)
		most = max(most, cold())
	}
	if most < before+0.15 {
		t.Errorf("the ring doesn't light the end of the tunnel: %.2f, and %.2f before", most, before)
	}
	if s.round.sonar.left != 0 || cold() > before+0.05 {
		t.Errorf("the ring has %d frames left at its end, and the tunnel is %.2f", s.round.sonar.left, cold())
	}
}

func TestEffectsDontChangeTheWorld(t *testing.T) {
	g := newGame([]*round{busyRound(t)}, 1, 1, &silence{}, &progress{})
	s := g.newScene()
	c := newPlayContext(80, 24, s)
	before := s.world().clone()
	s.clock.hold = 1 << 30
	c.wait(cardFrames + 40)
	w := s.world()
	if w.cells != before.cells || w.rng != before.rng || !slices.Equal(w.creatures, before.creatures) {
		t.Error("drawing has changed the world")
	}
	if s.round.reveal >= 0 {
		t.Error("the round is not uncovered")
	}
}

func TestCrumbs(t *testing.T) {
	var s crumbs
	fx := newEffects()
	for range maxCrumbs + 100 {
		s.add(crumb{x: fx.random(1, 30), y: 1})
	}
	if len(s.list) != maxCrumbs {
		t.Fatalf("%d crumbs", len(s.list))
	}
	floor := func(_, y int) bool { return y >= 10 }
	for range 400 {
		s.update(floor)
	}
	for _, c := range s.list {
		if !c.rests || int(c.y) >= 10 || int(c.y) < 4 {
			t.Fatalf("a crumb at %v, %v, resting %v", c.x, c.y, c.rests)
		}
	}
	s.jump(fx)
	s.update(floor)
	if s.list[0].rests {
		t.Error("no jump")
	}
}

// The end of a slide with 3 creatures and more runs at half speed, and the rules don't change.
func TestBigSlideIsSlow(t *testing.T) {
	for _, n := range []int{2, 3} {
		g := newGame([]*round{busyRound(t)}, 1, 1, &silence{}, &progress{})
		s := g.newScene()
		w := s.world()
		sleep(w)
		for i := range n {
			p := pos{2 + 3*i, 1}
			w.creatures[i].mover = mover{at: p, to: p}
		}
		for i := n; i < len(w.creatures); i++ {
			w.creatures[i].mood = moodDead
		}
		w.creatures[len(w.creatures)-1].mood = moodDazzled // The round goes on.
		s.input = func(*world) action { return action{dir: dirRight} }
		slow := 0
		for range 80 {
			s.tick()
			if s.round.isSlow() {
				slow++
			}
		}
		if want := slowCells * boolInt(n >= bigChain); slow != want {
			t.Errorf("%d creatures: %d slow ticks, want %d", n, slow, want)
		}
	}
}

// backgrounds returns the background colors of the round on a canvas.
func backgrounds(c *testContext) map[gp.Color]bool {
	colors := map[gp.Color]bool{}
	for y := range playH {
		for x := range sceneW {
			bg, _ := c.canvas.ZPixel(x, y).Px.Bg()
			colors[bg] = true
		}
	}
	return colors
}

// With 8-bit colors, a fade of the backgrounds would only make spots of other colors. So the light and the
// effects on the whole picture leave each background as it is, or make it black or white.
func TestFewColorsKeepBackgrounds(t *testing.T) {
	old := uses8Bit
	defer func() { uses8Bit = old }()
	uses8Bit = func() bool { return true }

	s := newTestGame(t).newScene()
	c := newPlayContext(sceneW, sceneH, s)
	sleep(s.world())
	s.clock.hold = 1 << 30
	c.wait(cardFrames + 40)
	plain := backgrounds(c)
	allowed := func(bg gp.Color) bool {
		white := shaders.RGB{R: 1, G: 0.96, B: 0.86}.Color()
		return plain[bg] || bg == gp.ColorFromRGB(0) || bg == white || bg == hex(0x9c6a20) || bg == dialogColor // The glass of the lantern, and the dialog.
	}
	check := func(name string, frames int, set func()) {
		for range frames {
			set()
			c.wait(1)
			for bg := range backgrounds(c) {
				if !allowed(bg) {
					t.Fatalf("%s: background %v", name, bg)
				}
			}
		}
		s.round.anger, s.round.won, s.paused, s.round.reveal, s.round.dead = 0, 0, false, -1, 0
		s.round.opened = irisFrames
	}
	check("anger", 3, func() { s.round.anger = 1 })
	check("won", 3, func() { s.round.won = 40 })
	check("pause", 3, func() { s.paused = true })
	s.round.startReveal()
	check("reveal", 20, func() {})
	s.round.opened = 0
	check("iris", irisFrames, func() {})
}

// The eyes of an angry creature stay red, also in the glow at the edge of the picture.
func TestAngryEyesAtTheEdge(t *testing.T) {
	s := newTestGame(t).newScene()
	c := newPlayContext(sceneW, sceneH, s)
	s.clock.hold = 1 << 30
	c.wait(cardFrames + 40)
	w := s.world()
	w.anger = 1
	cr := &w.creatures[0]
	cr.mover = mover{at: pos{1, 1}, to: pos{1, 1}}
	w.player.at, w.player.to = pos{10, 1}, pos{10, 1}
	c.wait(40)
	red := shaders.ToRGB(angryEye).Color()
	for x := cellW; x < 2*cellW; x++ {
		if c.canvas.ZPixel(x, cellH).Px.Fg == red {
			return
		}
	}
	t.Error("no red eyes")
}

// Slow lights change at most 10 times per second, so that the engine doesn't send the lit characters on each
// frame.
func TestSlowLights(t *testing.T) {
	s := newTestGame(t).newScene()
	rs := s.round
	rs.advanceLook()
	rs.reveal = -1
	var last []shaders.RGB
	changes := 0
	for frame := range gp.FPS {
		rs.ticks = frame
		rs.illuminate()
		var now []shaders.RGB
		for x, y := range rs.light.Area().Points() {
			now = append(now, rs.light.At(x, y))
		}
		if !slices.Equal(last, now) {
			changes++
			last = now
		}
	}
	if changes > 10 {
		t.Errorf("the light has changed %d times in a second", changes)
	}
}
