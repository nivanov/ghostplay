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
	"math/rand/v2"
	"slices"
	"strings"
	"testing"

	gp "github.com/nivanov/ghostplay"
	"github.com/nivanov/ghostplay/prefabs/particles"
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

func newTestEffects() (*effects, *gp.ParticleSprite) {
	fx := newEffects()
	fx.area = gp.NewRect(0, 0, gp.MustDim(fieldW, fieldH))
	return fx, fx.NewSprite("particles")
}

// playParticles updates the sprite of fx for some frames and returns on how many it had particles.
func playParticles(fx *effects, spr *gp.ParticleSprite, frames int) int {
	ctx := newTestContext(fieldW, fieldH)
	n := 0
	for range frames {
		fx.update()
		spr.Update(ctx)
		if spr.HasLiveParticles() {
			n++
		}
	}
	return n
}

func TestEmber(t *testing.T) {
	for range 100 {
		fx, spr := newTestEffects()
		p := fx.AddAtMost(1, func() { fx.ember(50, 30) })[0]
		if n := playParticles(fx, spr, 100); n < second || n > 2*second {
			t.Fatalf("an ember lives for %d frames, want 1 to 2 seconds", n)
		}
		if p.Y() >= 30 {
			t.Fatalf("the ember is in row %d, want it above the lava", p.Y())
		}
	}
}

// TestDots checks that dots move in steps of half a character, and that they fly behind the map.
func TestDots(t *testing.T) {
	for _, tt := range []struct {
		ch   rune
		x, y float32
		want rune
	}{
		{'■', 3.9, 2.1, '▀'}, {'■', 3.1, 2.5, '▄'},
		{'▪', 3.1, 2.1, '▘'}, {'▪', 3.5, 2.1, '▝'}, {'▪', 3.1, 2.5, '▖'}, {'▪', 3.5, 2.5, '▗'}, {'▪', -0.2, -0.2, '▗'},
		{'·', 3.1, 2.1, '·'}, {'#', 3.1, 2.1, '#'}, {'│', 3.1, 2.1, '│'},
	} {
		if got := dotChar(tt.ch, tt.x, tt.y); got != tt.want {
			t.Errorf("%c at (%g, %g) = %c, want %c", tt.ch, tt.x, tt.y, got, tt.want)
		}
	}

	for _, tt := range []struct {
		chars  string
		isSeen bool
	}{{"■", false}, {"▪", false}, {"·", false}, {"*", false}, {"│", true}, {"█", true}} {
		fx, _ := newTestEffects()
		fx.hides = func(x, y int) bool { return x == 5 && y == 5 }
		at := fx.add(particles.Particle{X: 5, Y: 5, Life: 9, Chars: tt.chars, Colors: goldColors})
		beside := fx.add(particles.Particle{X: 6, Y: 5, Life: 9, Chars: tt.chars, Colors: goldColors})
		if got := !at.Pixel().IsXRay(); got != tt.isSeen || beside.Pixel().IsXRay() {
			t.Errorf("%q is visible: %t, want %t", tt.chars, got, tt.isSeen)
		}
	}
}

// TestBurstIsMixed checks that a burst always has squares and ASCII characters.
func TestBurstIsMixed(t *testing.T) {
	fx, _ := newTestEffects()
	fx.burst(10, 0.1, particles.Particle{X: 5, Y: 5, Life: 20, Chars: "%;.", Colors: goldColors})
	ascii, dots := 0, 0
	for _, p := range fx.Emit(nil) {
		switch ch := p.Pixel().Char; {
		case ch == '%':
			ascii++
		case strings.ContainsRune("▘▝▖▗", ch):
			dots++
		}
	}
	if ascii != 5 || dots != 5 {
		t.Errorf("%d particles are ASCII and %d are squares, want 5 of each kind", ascii, dots)
	}
}

func TestParticleHitsWall(t *testing.T) {
	const wallY = 10
	for _, tt := range []struct {
		hit         particles.WallAction
		isAbove     bool // Whether it ends above the wall.
		isShortened bool
	}{
		{particles.PassWall, false, false},
		{particles.EndAtWall, true, true},
		{particles.BounceOffWall, true, false},
	} {
		fx, spr := newTestEffects()
		fx.wall = func(_, y int) bool { return y == wallY }
		ended := 0
		p := fx.add(particles.Particle{
			X: 5, Y: 5, VY: 0.5, Life: 20, Chars: "*", Colors: goldColors, Wall: tt.hit,
			OnEnd: func(_, _ float32) { ended++ },
		})
		n := playParticles(fx, spr, 30)
		if (n < 20) != tt.isShortened || ended != 1 || (p.Y() < wallY) != tt.isAbove {
			t.Errorf("hit %d: %d frames, ended %d times in row %d", tt.hit, n, ended, p.Y())
		}
	}
}

func TestClearEffects(t *testing.T) {
	fx, spr := newTestEffects()
	fx.burst(10, 1, particles.Particle{X: 5, Y: 5, Life: 50, Chars: "*", Colors: goldColors})
	fx.wave(5, 5, 10, lavaLight, 1, 50)
	fx.flash(5, 5, 10, lavaLight, 50)
	if playParticles(fx, spr, 5) != 5 {
		t.Error("there should be particles")
	}
	fx.clear()
	if playParticles(fx, spr, 5) != 0 || fx.Waves().Len() != 0 || fx.NumFlashes() != 0 {
		t.Error("the effects should be gone")
	}
}

// TestLabel checks that a label fades into the cave, without a dark box around it.
func TestLabel(t *testing.T) {
	s, ctx := newTestScene(t)
	ctx.wait(second)
	isFree := func(x, y int) bool { // Whether the label and what is beside it have only the cave behind them.
		for cx := x - 1; cx <= x+1; cx++ {
			for cy := y - 1; cy <= y; cy++ {
				if s.world.cells[cx][cy] != cellEmpty {
					return false
				}
			}
		}
		return true
	}
	x, y := 0, 0
	for cx := 1; cx < mapW-1; cx++ {
		for cy := 3; cy < mapH-1; cy++ {
			if isFree(cx, cy) {
				x, y = cx*cellW, cy*cellH+1
			}
		}
	}
	if x == 0 {
		t.Fatal("no free place")
	}
	s.fx.label("+", x, y)
	last := shaders.RGB{R: 9, G: 9, B: 9}
	for age := 1; age < labelTime; age++ {
		ctx.wait(1)
		at := y - age/10
		px, beside := ctx.canvas.ZPixel(x, at).Px, ctx.canvas.ZPixel(x+1, at).Px
		if px.Char != '+' {
			t.Fatalf("age %d: %v, want the label", age, px)
		}
		if bg, near := shaders.BgOf(px), shaders.BgOf(beside); max(bg.R-near.R, near.R-bg.R, bg.G-near.G, near.G-bg.G, bg.B-near.B, near.B-bg.B) > 0.06 {
			t.Errorf("age %d: the background is %v, and beside it %v", age, bg, near)
		}
		if fg := shaders.ToRGB(px.Fg); fg.R > last.R+0.02 {
			t.Errorf("age %d: the label gets brighter: %v after %v", age, fg, last)
		} else {
			last = fg
		}
	}
	ctx.wait(1)
	if len(s.fx.labels) != 0 {
		t.Error("the label should be gone")
	}
	if last.R > 0.25 {
		t.Errorf("the label is still bright at the end: %v", last)
	}
}

// TestDotsBehindActors checks that sparks don't make holes in the actors.
func TestDotsBehindActors(t *testing.T) {
	s, ctx := newTestScene(t)
	ctx.wait(second)
	p := s.world.player
	for dx := 1; dx < actorW-1; dx++ {
		for dy := range actorH {
			s.fx.add(particles.Particle{X: float32(p.px + dx), Y: float32(p.py + dy), Life: 20, Chars: "■", Colors: goldColors, Z: fxZ})
		}
	}
	ctx.wait(3)
	wantArea(t, ctx.canvas, s.fieldX+p.px+1, s.fieldY+p.py, "▀▀", "▛▜")
	if s.field.hidePlayer = true; s.hidesDots(p.px+1, p.py) && !s.world.cells[p.x()][p.y()].is(isLadder) {
		t.Error("a player that isn't visible hides nothing")
	}
}

func TestLightMap(t *testing.T) {
	var m shaders.LightMap
	m.Reset(gp.NewRect(0, 0, gp.MustDim(20, 10)), ambientLight)
	m.Add(10, 5, 6, lavaLight)
	near, far := m.At(10, 5), m.At(13, 5)
	if near.R <= far.R || far.R <= ambientLight.R || m.At(0, 0) != ambientLight {
		t.Errorf("near = %v, far = %v, corner = %v", near, far, m.At(0, 0))
	}
	m.Add(-3, 20, 9, lavaLight) // Partly outside.
}

// TestChase plays all acts on several widths.
func TestChase(t *testing.T) {
	for _, w := range []int{100, 161, 300} {
		fx, _ := newTestEffects()
		c := newChase(fx)
		changes, last, crushed := 0, 0, false
		for range 6000 {
			yams := len(c.yams)
			c.update(w, 9)
			fx.Emit(nil)
			crushed = crushed || c.act == 2 && c.guards[0].isGone && c.guards[1].dir == dirLeft
			if c.act != last {
				if c.act != (last+1)%3 {
					t.Errorf("width %d: act %d after act %d", w, c.act, last)
				}
				if last == 0 && yams != 0 {
					t.Errorf("width %d: %d yams are left", w, yams)
				}
				changes++
				last = c.act
			}
		}
		if changes < 3 || !crushed {
			t.Errorf("width %d: %d changes of the act, crushed = %t", w, changes, crushed)
		}
	}
}

// TestEffectsKeepWorld checks that a level is played in the same way with and without effects.
func TestEffectsKeepWorld(t *testing.T) {
	s, ctx := newTestScene(t)
	s.rng = rand.New(rand.NewPCG(1, 2))
	s.startLevel()
	w := newWorld(s.levels[0], rand.New(rand.NewPCG(1, 2)))
	ctx.frame(gp.KeyLoX)
	for s.world.ticks < 200 && s.phase == phasePlay {
		ctx.wait(1)
	}
	for in := actShootRight; w.ticks < s.world.ticks; in = actNone {
		w.tick(in)
	}
	got := s.world
	if w.ticks < 50 || w.cells != got.cells || w.player != got.player || w.guards != got.guards || w.rnd != got.rnd {
		t.Errorf("the effects have changed the world after %d ticks", w.ticks)
	}
}

// TestEndScreens draws both end screens on several sizes.
func TestEndScreens(t *testing.T) {
	levels, err := embeddedLevels()
	if err != nil {
		t.Fatal(err)
	}
	for _, dim := range [][2]int{{100, 34}, {161, 51}} {
		for _, isWon := range []bool{true, false} {
			s, ctx := newTestSceneOf(t, levels, dim[0], dim[1])
			ctx.wait(1)
			s.showEnd(isWon)
			ctx.wait(3 * second)
			if !s.sparks.HasLiveParticles() || s.fx.area != ctx.canvas.Rect() {
				t.Errorf("%v: no particles, or not on the whole screen: %v", dim, s.fx.area)
			}
			px := ctx.canvas.ZPixel(0, dim[1]-1).Px
			if isWon && px.Char != '▀' {
				t.Errorf("%v: no floor at the bottom: %v", dim, px)
			}
			if !isWon && shaders.BgOf(px).R < 0.3 {
				t.Errorf("%v: no lava at the bottom: %v", dim, px)
			}
			ctx.wantText(t, "[SPACE]    Menu")
		}
	}
}

// TestCaveIsNotLava checks that no cave is red, orange or yellow, also in the light of lava and yams.
func TestCaveIsNotLava(t *testing.T) {
	if gp.Uses8BitColors() {
		t.Skip("the cave is black")
	}
	for level := 1; level <= len(caveTints); level++ {
		for _, light := range []shaders.RGB{{}, lavaLight, lavaLight.Scale(2), yamLight.Scale(3), lavaLight.Add(yamLight), lampLight.Add(lavaLight)} {
			// Red and orange have far more red than blue. Yellow has little blue compared to both.
			c := caveColor(3, 5, caveTint(level), ambientLight, ambientLight.Add(light), 0.10)
			if c.R > c.G && c.B < 0.5*c.R || c.R > 0.85*c.G && c.B < 0.6*c.G {
				t.Errorf("level %d in the light %v is too close to lava: %v", level, light, c)
			}
		}
	}
}

// TestLavaSea checks that the waves have no steps, and that the cave is visible above them.
func TestLavaSea(t *testing.T) {
	const w, h, top = 200, 10, 6
	cave := shaders.RGB{R: 0, G: 0, B: 1}
	for tick := 0; tick < 3000; tick += lightTicks {
		c := gp.NewCanvas(gp.MustDim(w, h), gp.NewPixelBg(' ', gp.ColorBlack, cave.Color()))
		drawLavaSea(c, w, top, h, tick)
		last := 0
		for x := range w {
			level := 0 // Height of the lava in the column, in eighths of a row.
			for y := range h {
				px := c.ZPixel(x, y).Px
				if i := slices.Index(lowerBlocks, px.Char); i >= 0 {
					level += i + 1
					if shaders.BgOf(px) != shaders.ToRGB(cave.Color()) {
						t.Fatalf("tick %d: no cave behind the surface at %d, %d: %v", tick, x, y, px)
					}
				} else if px.Char != ' ' {
					level += 8
				}
			}
			if x > 0 && max(level-last, last-level) > 1 {
				t.Fatalf("tick %d: a step from %d to %d eighths in column %d", tick, last, level, x)
			}
			last = level
		}
	}
}

// TestLavaFill checks the surface of the lava in a level.
func TestLavaFill(t *testing.T) {
	w := newTestWorld(t, "   1      ", "#111111#  ", "PP        ")
	// The cells are in rows 12 and 13 of the map. The height is the one above the bottom of row 13.
	height := func(x, tick int) int {
		h := 0
		for y := 12 * cellH; y < 14*cellH; y++ {
			if w.cells[x/cellW][y/cellH].is(isLava) {
				h += min(lavaFill(w, x, y, tick), 8)
			}
		}
		return h
	}
	for tick := 0; tick < 3000; tick += lightTicks {
		// The cell on top is open on both sides.
		if a, b := height(4*cellW, tick), height(4*cellW+1, tick); a != 8*cellH+lavaSlope[0] || a != b {
			t.Fatalf("tick %d: the cell on top has the heights %d and %d", tick, a, b)
		}
		// The others are between walls, so they have only waves.
		for x := 5 * cellW; x < 8*cellW; x++ {
			h := height(x, tick)
			if h <= 8 || h > 16 {
				t.Fatalf("tick %d: height %d in column %d", tick, h, x)
			}
			if last := height(x-1, tick); x > 5*cellW && max(h-last, last-h) > 1 {
				t.Fatalf("tick %d: a step from %d to %d in column %d", tick, last, h, x)
			}
		}
	}
}

// TestLavaOnScreen checks that the lava of a level is drawn with a smooth surface.
func TestLavaOnScreen(t *testing.T) {
	s, ctx := newTestScene(t)
	ctx.wait(2 * second)
	partial := 0
	for x, y := range gp.NewRect(0, 0, gp.MustDim(fieldW, fieldH)).Points() {
		zpx := ctx.canvas.ZPixel(s.fieldX+x, s.fieldY+y)
		cl := s.world.cells[x/cellW][y/cellH]
		if !slices.Contains(lowerBlocks, zpx.Px.Char) || zpx.Z > 0 || cl.is(isWall|isLadder) {
			continue
		}
		partial++
		if !cl.is(isLava) || y%cellH != 0 {
			t.Errorf("a surface at (%d, %d)", x, y)
		}
	}
	if partial == 0 {
		t.Error("the lava has no surface")
	}
}
