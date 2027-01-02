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

func TestLightNotBehindPillar(t *testing.T) {
	// Pillars are at even columns and rows. The light is on the left of the one at 2, 2.
	w := testWorld(t, classicRules, 1)
	area := gp.NewRect(0, 0, gp.MustDim(w.w*tileW, w.h*tileH))
	center := func(x, y int) (int, int) { return x*tileW + tileW/2, y*tileH + 1 }
	for _, points := range []int{1, 3, 5} {
		m := &lightMap{w: w.w, h: w.h}
		for i := range w.w * w.h {
			m.walls[i] = w.tiles[i] == tileSolid
		}
		m.Reset(area, shaders.RGB{})
		x, y := center(1, 2)
		m.addLamp(float32(x), float32(y)+0.5, 40, shaders.RGB{R: 1, G: 1, B: 1}, points)
		if got := m.At(center(3, 2)); got != (shaders.RGB{}) {
			t.Errorf("%d points: light %v behind the pillar", points, got)
		}
		if m.At(center(1, 4)) == (shaders.RGB{}) || m.At(x+tileW/2, y) == (shaders.RGB{}) {
			t.Errorf("%d points: no light where nothing is in the way", points)
		}
	}
}

// A brick throws a shadow too, and the light of a bomb in the arena is the same as in the lightMap.
func TestLightOfBombBehindBrick(t *testing.T) {
	lightAt := func(row string) shaders.RGB {
		w := testWorld(t, classicRules, 1, "", row)
		v, c := renderArena(w)
		v.sprite.hidden = true
		v.light.shade(c, gp.NewRect(0, 0, c.Dim()), mood{dim: 1})
		return v.light.m.At(3*tileW+3, tileH+1)
	}
	if open, shut := lightAt(" o"), lightAt(" ob"); open == (shaders.RGB{}) || shut != (shaders.RGB{}) {
		t.Errorf("light 2 tiles from a bomb: %v without a brick, %v with one", open, shut)
	}
}

// Each tile that kills has a bright core in each frame of the flames, in a play scene with all effects. The
// blast wave and the shaking move characters after the fire is drawn.
func TestFireHasBrightCore(t *testing.T) {
	for nr := 1; nr <= numWorlds; nr++ {
		g := newTestGame(normalRules, nr*10-6)
		g.round.leg = legStage
		wd := testWorld(t, normalRules, nr*10-6)
		wd.powers.Bombs, wd.powers.Flame, wd.powers.FlamePass = 4, 5, true
		for _, b := range [][2]int{{3, 3}, {7, 3}, {7, 5}, {11, 3}} {
			wd.addBomb(wd.cell(b[0], b[1]), 2, false)
		}
		// Bricks burn, and grass carries the fire on.
		wd.tiles[wd.cell(3, 5)], wd.tiles[wd.cell(1, 3)] = tileBrick, tileBrick
		for x := 12; x < 16; x++ {
			wd.extras.ground[wd.cell(x, 3)] = groundGrass
		}
		s, c := playIn(96, 32, g, wd)
		s.input = func(*world) move { return move{} }
		hot, dark := 0, 0
		for frame := range 120 {
			c.wait(1)
			for cell := range wd.w * wd.h {
				if !wd.isHot(cell) {
					continue
				}
				x, y := wd.xy(cell)
				for dx := 2; dx <= 3; dx++ {
					px, py := x*tileW+dx, y*tileH+1
					zpx := c.canvas.ZPixel(px, py)
					if !arenaRect(c.camera).Contains(px, py) || zpx.Z >= playerZ {
						continue // Actors, particles and text are over the fire.
					}
					hot++
					fg, bg := shaders.ToRGB(zpx.Px.Fg), shaders.BgOf(zpx.Px)
					if zpx.Px.Char != '▀' || min(fg.R, bg.R) < 0.8 {
						if dark++; dark == 1 {
							t.Errorf("world %d, frame %d, tile %d, %d: %q with red %.2f and %.2f", nr, frame, x, y, zpx.Px.Char, fg.R, bg.R)
						}
					}
				}
			}
		}
		if hot < 100 || dark > 0 {
			t.Errorf("world %d: %d of %d characters of tiles that kill have no bright core", nr, dark, hot)
		}
	}
}

// The heat tells what kills: a core in each tile that does, and at most dark orange everywhere else.
func TestFireHeat(t *testing.T) {
	w := testWorld(t, classicRules, 1)
	w.powers.Flame = maxFlame
	w.addBomb(w.cell(5, 5), 1, false)
	v := newArenaView(w, false)
	for frame := range 60 {
		v.update()
		w.tick(move{})
		w.tick(move{})
		for x := range v.fire.w {
			for y := range v.fire.h {
				isHot := w.isHot(w.cell(x/tileW, y/(2*tileH)))
				tx, ty := x%tileW, y%(2*tileH)
				core := tx > 0 && tx < tileW-1 && ty > 0 && ty < 2*tileH-1
				if h := v.fire.at(x, y); isHot && core && h < minCore || !isHot && h > maxOutside {
					t.Fatalf("frame %d at %d, %d: heat %.2f, kills %v", frame, x, y, h, isHot)
				}
			}
		}
	}
}
