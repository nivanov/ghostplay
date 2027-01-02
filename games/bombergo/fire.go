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

const (
	maxOutside = 0.36 // The most heat outside of the tiles that kill. It is dark orange.
	minCore    = 0.62 // The least heat in the middle of a tile that kills.
	minHeat    = 0.05 // Below this, nothing is visible.
)

// fire is a field of heat over an arena. It has 2 values in each character, one above the other.
type fire struct {
	view  *arenaView
	w, h  int
	heat  []float32
	next  []float32
	hot   [maxCells]bool // The tiles that kill.
	isOut bool           // Whether there is no heat at all.
}

func newFire(v *arenaView) *fire {
	f := &fire{view: v, w: v.world.w * tileW, h: v.world.h * tileH * 2}
	f.heat, f.next = make([]float32, f.w*f.h), make([]float32, f.w*f.h)
	return f
}

// update lets the heat rise and cool down. It has to be called on each frame, and works on some of them.
func (f *fire) update() {
	v := f.view
	w := v.world
	if v.tick%lightTicks != 0 {
		return
	}
	hasFire := false
	for i := range w.w * w.h {
		f.hot[i] = w.isHot(i)
		hasFire = hasFire || f.hot[i]
	}
	if !hasFire && f.isOut {
		return
	}
	t := float32(v.tick)
	sum := float32(0)
	for y := range f.h {
		wind := shaders.Noise(float32(y)*0.13, t*0.05) - 0.5
		for x := range f.w {
			at := func(dx, dy int) float32 {
				x, y := x+dx, y+dy
				if x < 0 || y < 0 || x >= f.w || y >= f.h {
					return 0
				}
				return f.heat[y*f.w+x]
			}
			side := 1
			if n := shaders.Noise(float32(x)*0.3, float32(y)*0.3-t*0.2); n+wind < 0.5 {
				side = -1
			}
			h := 0.38*at(0, 1) + 0.24*at(side, 1) + 0.16*at(0, 2) + 0.17*at(0, 0)
			h -= 0.016 + 0.03*shaders.Hash(x, y+int(t)*7)
			if cell := y/(2*tileH)*w.w + x/tileW; f.hot[cell] {
				h = max(h, 0.55+0.45*shaders.Noise(float32(x)*0.45, float32(y)*0.45+t*0.35))
			} else if w.tiles[cell] == tileSolid { // It goes around pillars.
				h *= 0.6
			}
			h = max(h, 0)
			f.next[y*f.w+x] = h
			sum += h
		}
	}
	f.heat, f.next = f.next, f.heat
	f.isOut = !hasFire && sum < 0.5
	if f.isOut {
		clear(f.heat)
	}
}

// add adds heat around a position in characters, for example for smoke.
func (f *fire) add(x, y float32, heat float32) {
	cx, cy := floor(x), floor(y*2)
	for dy := -3; dy <= 3; dy++ {
		for dx := -3; dx <= 3; dx++ {
			if px, py := cx+dx, cy+dy; px >= 0 && py >= 0 && px < f.w && py < f.h {
				f.heat[py*f.w+px] = max(f.heat[py*f.w+px], heat*(1-float32(dx*dx+dy*dy)/20))
			}
		}
	}
	f.isOut = false
}

// at returns the heat of a half of a character. It never looks as if a tile kills when it doesn't, or the other
// way round.
func (f *fire) at(x, y int) float32 {
	if x < 0 || y < 0 || x >= f.w || y >= f.h {
		return 0
	}
	h := f.heat[y*f.w+x]
	w := f.view.world
	cell := y/(2*tileH)*w.w + x/tileW
	if !w.isHot(cell) {
		return min(h, maxOutside)
	}
	tx, ty := x%tileW, y%(2*tileH)
	if tx > 0 && tx < tileW-1 && ty > 0 && ty < 2*tileH-1 {
		return max(h, minCore)
	}
	return max(h, 0.5)
}

// heatColor returns the color of heat: smoke, dark red, orange, yellow and white.
func heatColor(h float32) shaders.RGB {
	stops := [...]struct {
		at float32
		c  shaders.RGB
	}{
		{0.00, shaders.RGB{R: 0.10, G: 0.10, B: 0.11}}, {0.14, shaders.RGB{R: 0.17, G: 0.14, B: 0.14}}, {0.24, shaders.RGB{R: 0.32, G: 0.08, B: 0.05}},
		{0.36, shaders.RGB{R: 0.62, G: 0.20, B: 0.05}}, {0.55, shaders.RGB{R: 0.96, G: 0.45, B: 0.08}}, {0.72, shaders.RGB{R: 1.00, G: 0.75, B: 0.22}},
		{0.90, shaders.RGB{R: 1.00, G: 0.95, B: 0.68}}, {1.00, shaders.RGB{R: 1, G: 1, B: 1}},
	}
	for i := 1; i < len(stops); i++ {
		if a, b := stops[i-1], stops[i]; h <= b.at {
			return a.c.Mix(b.c, (h-a.at)/(b.at-a.at))
		}
	}
	return stops[len(stops)-1].c
}

// cover draws the fire over a character at a position of the arena, and returns it with its new colors.
func (f *fire) cover(px gp.Pixel, fg, bg shaders.RGB, x, y, z int) (gp.Pixel, shaders.RGB, shaders.RGB) {
	if f.isOut {
		return px, fg, bg
	}
	top, bottom := f.at(x, 2*y), f.at(x, 2*y+1)
	heat := max(top, bottom)
	if heat < minHeat {
		return px, fg, bg
	}
	if heat > maxOutside { // A tile that kills.
		if z >= playerZ { // Somebody who is safe in the fire.
			return px, fg, bg
		}
		return px.WithChar('▀'), heatColor(top), heatColor(bottom)
	}
	c := heatColor(heat)
	part := min((heat-minHeat)/(maxOutside-minHeat), 1)
	if z > 0 || gp.Uses8BitColors() { // Actors stay visible in smoke.
		return px, fg, bg.Mix(c, 0.5*part)
	}
	bg = bg.Mix(c, 0.75*part)
	if px.Char == ' ' || part > 0.3 {
		char := '░'
		if part > 0.6 {
			char = '▒'
		}
		return px.WithChar(char), c.Scale(1.25).Mix(bg, 1-part), bg
	}
	return px, fg.Mix(c, part), bg
}
